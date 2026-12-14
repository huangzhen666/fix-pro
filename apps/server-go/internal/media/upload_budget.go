package media

import (
	"context"
	"database/sql"
	"net/http"

	"github.com/fixpro/server/internal/platform/auth"
	"github.com/fixpro/server/internal/platform/httpx"
)

// Reserve both budgets before sending any bytes to OSS. Keep the reservation
// even on a failed write because a timeout can hide a successful OSS request.
func (s *Service) reserveUpload(ctx context.Context, p auth.Principal, size int64) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	account := p.SubjectID
	if p.AdminUserID > 0 {
		account = p.AdminUserID
	}
	limits := s.uploadLimits
	ok, err := consumeUploadBudget(ctx, tx, p.OrgID, p.Role, account, size, limits.AccountCount, limits.AccountBytes)
	if err != nil {
		return err
	}
	if !ok {
		return httpx.E("MEDIA_ACCOUNT_UPLOAD_LIMIT", "今日上传额度已用完，请明天再试", http.StatusTooManyRequests)
	}
	ok, err = consumeUploadBudget(ctx, tx, 0, "GLOBAL", 0, size, limits.GlobalCount, limits.GlobalBytes)
	if err != nil {
		return err
	}
	if !ok {
		return httpx.E("MEDIA_GLOBAL_UPLOAD_LIMIT", "今天上传量已达上限，请明天再试", http.StatusTooManyRequests)
	}
	return tx.Commit()
}

func consumeUploadBudget(ctx context.Context, tx *sql.Tx, orgID int64, role string, subjectID, size, maxCount, maxBytes int64) (bool, error) {
	if size > maxBytes {
		return false, nil
	}
	// Lock and update the same row across all server instances. An older
	// transaction waiting across midnight cannot reset a newer day's counters.
	result, err := tx.ExecContext(ctx, `
		INSERT INTO media_upload_budget AS b (org_id, role, subject_id, upload_day, uploads, bytes)
		VALUES ($1, $2, $3, timezone('Asia/Shanghai', CURRENT_TIMESTAMP)::date, 1, $4)
		ON CONFLICT (org_id, role, subject_id) DO UPDATE SET
			upload_day = GREATEST(b.upload_day, EXCLUDED.upload_day),
			uploads = CASE WHEN b.upload_day < EXCLUDED.upload_day THEN 1 ELSE b.uploads + 1 END,
			bytes = CASE WHEN b.upload_day < EXCLUDED.upload_day THEN EXCLUDED.bytes ELSE b.bytes + EXCLUDED.bytes END
		WHERE b.upload_day < EXCLUDED.upload_day OR (b.uploads < $5 AND b.bytes <= $6 - $4)
	`, orgID, role, subjectID, size, maxCount, maxBytes)
	if err != nil {
		return false, err
	}
	rows, err := result.RowsAffected()
	return rows == 1, err
}
