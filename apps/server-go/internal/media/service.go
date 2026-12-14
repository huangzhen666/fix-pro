package media

import (
	"bufio"
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"go.uber.org/zap"

	"github.com/fixpro/server/internal/platform/auth"
	"github.com/fixpro/server/internal/platform/config"
	"github.com/fixpro/server/internal/platform/database"
	"github.com/fixpro/server/internal/platform/httpx"
	"github.com/fixpro/server/internal/platform/logging"
)

type Service struct {
	db           *sql.DB
	store        storage
	uploadLimits *config.MediaUploadLimits
}
type Uploaded struct {
	ID          string `json:"id"`
	MediaType   string `json:"mediaType"`
	ContentType string `json:"contentType"`
	Size        int64  `json:"size"`
}
type asset struct {
	ID, OrgID, OwnerID                                            int64
	OwnerType, Purpose, MediaType, Name, Key, ContentType, Status string
	Size                                                          int64
}

func New(db *sql.DB, root string) (*Service, error) {
	store, err := newLocalStorage(root)
	if err != nil {
		return nil, err
	}
	return &Service{db: db, store: store}, nil
}

func (s *Service) Upload(ctx context.Context, p auth.Principal, fh *multipart.FileHeader, purpose string, imageOnly bool) (Uploaded, error) {
	ownerType, ownerID := "ADMIN", int64(0)
	if p.Role == "CUSTOMER" {
		ownerType, ownerID = "CUSTOMER", p.SubjectID
	}
	return s.upload(ctx, p, fh, purpose, imageOnly, ownerType, ownerID)
}

func (s *Service) UploadWorkOrder(ctx context.Context, p auth.Principal, workOrderID int64, fh *multipart.FileHeader) (Uploaded, error) {
	if p.Role != "WORKER" {
		return Uploaded{}, httpx.E("FORBIDDEN", "无权上传工单证据", 403)
	}
	return s.upload(ctx, p, fh, "WORK_ORDER_EVIDENCE", false, "WORK_ORDER", workOrderID)
}

func (s *Service) upload(ctx context.Context, p auth.Principal, fh *multipart.FileHeader, purpose string, imageOnly bool, ownerType string, ownerID int64) (Uploaded, error) {
	if fh == nil || fh.Size <= 0 {
		return Uploaded{}, httpx.E("MEDIA_NOT_FOUND", "请选择文件", 400)
	}
	limit := uploadLimit(purpose, imageOnly)
	if fh.Size > limit {
		return Uploaded{}, uploadSizeError(limit)
	}
	f, err := fh.Open()
	if err != nil {
		return Uploaded{}, err
	}
	defer f.Close()
	br := bufio.NewReader(f)
	head, err := br.Peek(min(16, int(fh.Size)))
	if err != nil && err != io.EOF {
		return Uploaded{}, err
	}
	ct, kind, ext := detect(head)
	if ct == "" || (imageOnly && kind != "IMAGE") {
		return Uploaded{}, httpx.E("MEDIA_TYPE_NOT_SUPPORTED", "文件内容或类型不支持", 400)
	}
	if kind == "IMAGE" && fh.Size > MaxImageBytes {
		return Uploaded{}, uploadSizeError(MaxImageBytes)
	}
	key := strings.ToLower(purpose) + "/" + randomName() + ext
	if _, err = f.Seek(0, io.SeekStart); err != nil {
		return Uploaded{}, err
	}
	if s.uploadLimits != nil {
		if err := s.reserveUpload(ctx, p, fh.Size); err != nil {
			return Uploaded{}, err
		}
	}
	if err = s.store.Put(ctx, key, ct, fh.Size, f); err != nil {
		if s.uploadLimits != nil {
			failure := httpx.E("MEDIA_STORAGE_UNAVAILABLE", "暂时无法上传，请稍后重试", http.StatusServiceUnavailable)
			failure.Cause = err
			return Uploaded{}, failure
		}
		return Uploaded{}, err
	}
	tx, err := database.BeginTx(ctx, s.db)
	if err != nil {
		s.removeUnregisteredUpload(ctx, key)
		return Uploaded{}, err
	}
	defer tx.Rollback()
	var id int64
	err = tx.QueryRowContext(ctx, `INSERT INTO media_asset(org_id,owner_type,owner_id,purpose,media_type,original_name,object_key,content_type,size_bytes,status) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,'READY') RETURNING id`, p.OrgID, ownerType, ownerID, purpose, kind, safeName(fh.Filename), key, ct, fh.Size).Scan(&id)
	if err != nil {
		_ = tx.Rollback()
		s.removeUnregisteredUpload(ctx, key)
		return Uploaded{}, err
	}
	if err := tx.Commit(); err != nil {
		// Keep the object because a lost connection can hide a successful commit.
		return Uploaded{}, err
	}
	logging.Bind(ctx, zap.String("mediaId", fmt.Sprint(id)))
	logging.Event(ctx, "media", "media.uploaded", zap.Int64("size", fh.Size), zap.String("contentType", ct))
	return Uploaded{ID: fmt.Sprint(id), MediaType: kind, ContentType: ct, Size: fh.Size}, nil
}

func (s *Service) removeUnregisteredUpload(ctx context.Context, key string) {
	cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	_ = s.store.Remove(cleanupCtx, key)
}

func (s *Service) Read(ctx context.Context, id int64, p *auth.Principal, public bool) (asset, readSeekCloser, error) {
	a, err := s.get(ctx, id)
	if err != nil {
		return asset{}, nil, err
	}
	if public {
		var n int
		err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM sku_snapshot_media WHERE org_id=$1 AND media_id=$2 AND media_id=$3`, a.OrgID, id, id).Scan(&n)
		if err != nil {
			return asset{}, nil, err
		}
		if n == 0 {
			return asset{}, nil, httpx.E("MEDIA_ACCESS_DENIED", "媒体未公开", 403)
		}
	} else if p == nil || a.OrgID != p.OrgID {
		return asset{}, nil, httpx.E("MEDIA_NOT_FOUND", "媒体不存在", 404)
	} else if p != nil && p.Role == "CUSTOMER" {
		allowed := a.OrgID == p.OrgID && a.OwnerType == "CUSTOMER" && a.OwnerID == p.SubjectID
		if !allowed && a.OrgID == p.OrgID && a.OwnerType == "WORK_ORDER" && a.Purpose == "WORK_ORDER_EVIDENCE" {
			var count int
			if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM work_order_evidence e JOIN work_order w ON w.org_id=e.org_id AND w.id=e.work_order_id JOIN customer_order o ON o.org_id=w.org_id AND o.id=w.order_id WHERE e.org_id=$1 AND e.media_id=$2 AND e.customer_visible=true AND o.customer_id=$3`, p.OrgID, id, p.SubjectID).Scan(&count); err != nil {
				return asset{}, nil, err
			}
			allowed = count > 0
		}
		if !allowed {
			return asset{}, nil, httpx.E("MEDIA_NOT_FOUND", "媒体不存在", 404)
		}
	} else if p != nil && p.Role == "WORKER" {
		allowed := a.OrgID == p.OrgID && ((a.OwnerType == "WORK_ORDER" && a.Purpose == "WORK_ORDER_EVIDENCE") || (a.OwnerType == "CUSTOMER" && a.Purpose == "DEMAND_EVIDENCE"))
		if allowed {
			var count int
			if err = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM work_order w WHERE w.org_id=$1 AND w.assignee_id=$2 AND ((w.id=$3 AND EXISTS (SELECT 1 FROM work_order_evidence e WHERE e.org_id=w.org_id AND e.work_order_id=w.id AND e.media_id=$4)) OR (EXISTS (SELECT 1 FROM work_order_item wi JOIN order_item_media om ON om.org_id=wi.org_id AND om.order_item_id=wi.order_item_id WHERE wi.org_id=w.org_id AND wi.work_order_id=w.id AND om.media_id=$4)))`, p.OrgID, p.SubjectID, a.OwnerID, a.ID).Scan(&count); err != nil {
				return asset{}, nil, err
			}
			allowed = count > 0
		}
		if !allowed {
			return asset{}, nil, httpx.E("MEDIA_NOT_FOUND", "媒体不存在", 404)
		}
	}
	if a.Status != "READY" {
		return asset{}, nil, httpx.E("MEDIA_NOT_READY", "媒体不可用", 409)
	}
	f, err := s.store.Open(ctx, a.Key, a.Size)
	if errors.Is(err, errInvalidKey) {
		return asset{}, nil, httpx.E("MEDIA_ACCESS_DENIED", "非法媒体路径", 403)
	}
	if errors.Is(err, fs.ErrNotExist) {
		return asset{}, nil, httpx.E("MEDIA_NOT_FOUND", "媒体文件不存在", 404)
	}
	if err == nil {
		logging.Bind(ctx, zap.String("mediaId", fmt.Sprint(a.ID)))
		logging.Event(ctx, "media", "media.download_opened")
	}
	return a, f, err
}
func (s *Service) Delete(ctx context.Context, id int64, p auth.Principal) error {
	tx, e := database.BeginTx(ctx, s.db)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	var org, owner int64
	var ownerType, key string
	var deletedAt sql.NullTime
	e = tx.QueryRowContext(ctx, `SELECT org_id,owner_id,owner_type,object_key,object_deleted_at FROM media_asset WHERE id=$1 FOR UPDATE`, id).Scan(&org, &owner, &ownerType, &key, &deletedAt)
	if e == sql.ErrNoRows {
		return httpx.E("MEDIA_NOT_FOUND", "媒体不存在", 404)
	}
	if e != nil {
		return e
	}
	if org != p.OrgID || (p.Role == "CUSTOMER" && (ownerType != "CUSTOMER" || owner != p.SubjectID)) || (p.Role != "CUSTOMER" && p.Role != "ADMIN") {
		return httpx.E("MEDIA_NOT_FOUND", "媒体不存在", 404)
	}
	var refs int
	e = tx.QueryRowContext(ctx, `SELECT (SELECT count(*) FROM sku_snapshot_media WHERE media_id=$1)+(SELECT count(*) FROM service_sku WHERE cover_media_id=$1)+(SELECT count(*) FROM service_sku_media WHERE media_id=$1)+(SELECT count(*) FROM shopping_cart_item_media WHERE media_id=$1)+(SELECT count(*) FROM order_item_media WHERE media_id=$1)+(SELECT count(*) FROM order_demand_history_media WHERE media_id=$1)+(SELECT count(*) FROM employee_account WHERE avatar_media_id=$1)+(SELECT count(*) FROM worker_certificate_media WHERE media_id=$1)+(SELECT count(*) FROM work_order_evidence WHERE media_id=$1)+(SELECT count(*) FROM customer WHERE avatar_media_id=$1)+(SELECT count(*) FROM work_order_event WHERE CASE WHEN event_code IN ('EVIDENCE_REPLACED','EVIDENCE_REMOVED') THEN note::jsonb->>'previousMediaId' END=CAST($1 AS text))`, id).Scan(&refs)
	if e != nil {
		return e
	}
	if refs > 0 {
		return httpx.E("MEDIA_ACCESS_DENIED", "媒体已被业务引用", 403)
	}
	if _, e = tx.ExecContext(ctx, `UPDATE media_asset SET status='VOID' WHERE id=$1`, id); e != nil {
		return e
	}
	if e = tx.Commit(); e != nil {
		return e
	}
	if deletedAt.Valid {
		return nil
	}
	return s.removeVoidedObject(ctx, id, key)
}

func (s *Service) removeVoidedObject(ctx context.Context, id int64, key string) error {
	if err := s.store.Remove(ctx, key); err != nil {
		if errors.Is(err, errInvalidKey) {
			return httpx.E("MEDIA_ACCESS_DENIED", "非法媒体路径", 403)
		}
		return err
	}
	_, err := s.db.ExecContext(ctx, `UPDATE media_asset SET object_deleted_at=now() WHERE id=$1 AND status='VOID' AND object_deleted_at IS NULL`, id)
	return err
}

func (s *Service) get(ctx context.Context, id int64) (asset, error) {
	var a asset
	err := s.db.QueryRowContext(ctx, `SELECT id,org_id,owner_type,owner_id,purpose,media_type,original_name,object_key,content_type,size_bytes,status FROM media_asset WHERE id=$1`, id).Scan(&a.ID, &a.OrgID, &a.OwnerType, &a.OwnerID, &a.Purpose, &a.MediaType, &a.Name, &a.Key, &a.ContentType, &a.Size, &a.Status)
	if err == sql.ErrNoRows {
		return asset{}, httpx.E("MEDIA_NOT_FOUND", "媒体不存在", 404)
	}
	return a, err
}
func detect(h []byte) (string, string, string) {
	if len(h) >= 3 && h[0] == 0xff && h[1] == 0xd8 && h[2] == 0xff {
		return "image/jpeg", "IMAGE", ".jpg"
	}
	if len(h) >= 8 && string(h[1:4]) == "PNG" && h[0] == 0x89 {
		return "image/png", "IMAGE", ".png"
	}
	if len(h) >= 12 && string(h[:4]) == "RIFF" && string(h[8:12]) == "WEBP" {
		return "image/webp", "IMAGE", ".webp"
	}
	if len(h) >= 8 && string(h[4:8]) == "ftyp" {
		return "video/mp4", "VIDEO", ".mp4"
	}
	return "", "", ""
}
func randomName() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}
func safeName(v string) string {
	return strings.NewReplacer("\r", "_", "\n", "_", "\"", "_", "\\", "_").Replace(filepath.Base(v))
}
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
