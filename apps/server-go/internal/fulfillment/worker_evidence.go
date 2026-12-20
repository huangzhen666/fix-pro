package fulfillment

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/fixpro/server/internal/platform/auth"
	"github.com/fixpro/server/internal/platform/database"
	"github.com/fixpro/server/internal/platform/httpx"
)

type ReplaceEvidenceRequest struct {
	MediaID         int64 `json:"mediaId"`
	PreviousMediaID int64 `json:"previousMediaId"`
	Version         int   `json:"version"`
}

func (s *Service) ReplaceEvidence(ctx context.Context, p auth.Principal, id, evidenceID int64, req ReplaceEvidenceRequest) error {
	if req.MediaID <= 0 || req.PreviousMediaID <= 0 || evidenceID <= 0 {
		return httpx.E("VALIDATION_ERROR", "请选择要替换的凭证", 400)
	}
	return s.writeWorkerEvidence(ctx, p, id, evidenceID, EvidenceRequest{MediaID: req.MediaID, Version: req.Version}, req.PreviousMediaID)
}

// Serialize evidence changes with submission and reassignment on the work-order row.
// Corrections retain the old asset and append an event instead of deleting files.
func (s *Service) writeWorkerEvidence(ctx context.Context, p auth.Principal, id, evidenceID int64, req EvidenceRequest, previous int64) error {
	if p.Role != "WORKER" {
		return httpx.E("FORBIDDEN", "无权操作工单凭证", 403)
	}
	if evidenceID == 0 && (req.Stage != "BEFORE" && req.Stage != "AFTER" || req.WorkOrderItemID <= 0 || req.UnitNo < 1 || req.UnitNo > 32) {
		return httpx.E("EVIDENCE_SLOT_INVALID", "请选择有效的凭证位置，每阶段最多32份", 400)
	}
	tx, err := database.BeginTx(ctx, s.db)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var status string
	var version, round int
	err = tx.QueryRowContext(ctx, `SELECT status,version,visit_round FROM work_order WHERE org_id=$1 AND id=$2 AND assignee_id=$3 FOR UPDATE`, p.OrgID, id, p.SubjectID).Scan(&status, &version, &round)
	if err == sql.ErrNoRows {
		return httpx.E("WORK_ORDER_NOT_ASSIGNED_TO_YOU", "工单不属于当前师傅", 403)
	}
	if err != nil {
		return err
	}
	if status != WorkOrderPendingArrival && status != WorkOrderArrived && status != WorkOrderInService {
		return httpx.E("WORK_ORDER_STATUS_CONFLICT", "当前工单凭证仅可查看，不能修改", 409)
	}
	if (round > 1 || req.Version > 0 || evidenceID > 0) && req.Version != version {
		return httpx.E("RESOURCE_VERSION_CONFLICT", "工单已更新，请刷新后重试", 409)
	}
	var accessible bool
	if err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM media_asset WHERE org_id=$1 AND id=$2 AND owner_type='WORK_ORDER' AND owner_id=$3 AND purpose='WORK_ORDER_EVIDENCE' AND status='READY' FOR SHARE)`, p.OrgID, req.MediaID, id).Scan(&accessible); err != nil {
		return err
	}
	if !accessible {
		return httpx.E("EVIDENCE_NOT_ACCESSIBLE", "文件不存在或不属于当前工单", 403)
	}
	var oldMedia int64
	if evidenceID > 0 {
		err = tx.QueryRowContext(ctx, `SELECT media_id,work_order_item_id,unit_no,stage FROM work_order_evidence WHERE org_id=$1 AND work_order_id=$2 AND id=$3 AND visit_round=(SELECT visit_round FROM work_order WHERE org_id=$1 AND id=$2) FOR UPDATE`, p.OrgID, id, evidenceID).Scan(&oldMedia, &req.WorkOrderItemID, &req.UnitNo, &req.Stage)
		if err == sql.ErrNoRows {
			return httpx.E("EVIDENCE_NOT_FOUND", "凭证不存在，请刷新后重试", 404)
		}
		if err != nil {
			return err
		}
		if oldMedia == req.MediaID {
			return tx.Commit()
		}
		if oldMedia != previous {
			return httpx.E("EVIDENCE_CHANGED", "该凭证已被更正，请刷新后重试", 409)
		}
	} else {
		var itemExists bool
		if err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM work_order_item WHERE org_id=$1 AND work_order_id=$2 AND id=$3)`, p.OrgID, id, req.WorkOrderItemID).Scan(&itemExists); err != nil {
			return err
		}
		if !itemExists {
			return httpx.E("EVIDENCE_SLOT_INVALID", "服务项目不属于当前工单", 400)
		}
		err = tx.QueryRowContext(ctx, `SELECT id,media_id FROM work_order_evidence WHERE org_id=$1 AND work_order_id=$2 AND work_order_item_id=$3 AND unit_no=$4 AND stage=$5 AND visit_round=(SELECT visit_round FROM work_order WHERE org_id=$1 AND id=$2)`, p.OrgID, id, req.WorkOrderItemID, req.UnitNo, req.Stage).Scan(&evidenceID, &oldMedia)
		if err != nil && err != sql.ErrNoRows {
			return err
		}
		if err == nil {
			if oldMedia == req.MediaID {
				return tx.Commit()
			}
			return httpx.E("EVIDENCE_SLOT_FILLED", "该位置已有凭证，请刷新后重试", 409)
		}
	}
	var duplicate bool
	if err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM work_order_evidence WHERE org_id=$1 AND work_order_id=$2 AND media_id=$3)`, p.OrgID, id, req.MediaID).Scan(&duplicate); err != nil {
		return err
	}
	if duplicate {
		return httpx.E("EVIDENCE_SLOT_FILLED", "该文件已经用于其他凭证", 409)
	}
	event := "EVIDENCE_UPLOADED"
	if oldMedia > 0 {
		_, err = tx.ExecContext(ctx, `UPDATE work_order_evidence SET media_id=$1,uploaded_by=$2,created_at=CURRENT_TIMESTAMP WHERE org_id=$3 AND work_order_id=$4 AND id=$5`, req.MediaID, p.SubjectID, p.OrgID, id, evidenceID)
		event = "EVIDENCE_REPLACED"
	} else {
		visible := true
		if req.CustomerVisible != nil {
			visible = *req.CustomerVisible
		}
		err = tx.QueryRowContext(ctx, `INSERT INTO work_order_evidence(org_id,work_order_id,media_id,stage,work_order_item_id,unit_no,customer_visible,uploaded_by,visit_round) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING id`, p.OrgID, id, req.MediaID, req.Stage, req.WorkOrderItemID, req.UnitNo, visible, p.SubjectID, round).Scan(&evidenceID)
	}
	if err != nil {
		return err
	}
	note, _ := json.Marshal(map[string]any{"evidenceId": fmt.Sprint(evidenceID), "itemId": fmt.Sprint(req.WorkOrderItemID), "stage": req.Stage, "unitNo": req.UnitNo, "previousMediaId": fmt.Sprint(oldMedia), "mediaId": fmt.Sprint(req.MediaID)})
	if event == "EVIDENCE_REPLACED" {
		if _, err = tx.ExecContext(ctx, `INSERT INTO work_order_event(org_id,work_order_id,event_code,operator_type,operator_id,note) VALUES($1,$2,$3,'WORKER',$4,$5)`, p.OrgID, id, event, p.SubjectID, string(note)); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// DeleteEvidence removes a gallery entry while retaining the source and an audit trail.
func (s *Service) DeleteEvidence(ctx context.Context, p auth.Principal, id, evidenceID int64, req ReplaceEvidenceRequest) error {
	if p.Role != "WORKER" {
		return httpx.E("FORBIDDEN", "无权操作工单凭证", 403)
	}
	if evidenceID <= 0 || req.PreviousMediaID <= 0 {
		return httpx.E("VALIDATION_ERROR", "请选择要删除的凭证", 400)
	}
	tx, err := database.BeginTx(ctx, s.db)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var status string
	var version, round int
	err = tx.QueryRowContext(ctx, `SELECT status,version,visit_round FROM work_order WHERE org_id=$1 AND id=$2 AND assignee_id=$3 FOR UPDATE`, p.OrgID, id, p.SubjectID).Scan(&status, &version, &round)
	if err == sql.ErrNoRows {
		return httpx.E("WORK_ORDER_NOT_ASSIGNED_TO_YOU", "工单不属于当前师傅", 403)
	}
	if err != nil {
		return err
	}
	if status != WorkOrderPendingArrival && status != WorkOrderArrived && status != WorkOrderInService {
		return httpx.E("WORK_ORDER_STATUS_CONFLICT", "当前工单凭证仅可查看，不能修改", 409)
	}
	if req.Version != version {
		return httpx.E("RESOURCE_VERSION_CONFLICT", "工单已更新，请刷新后重试", 409)
	}
	var mediaID, itemID int64
	var stage string
	var unit int
	err = tx.QueryRowContext(ctx, `SELECT media_id,work_order_item_id,stage,unit_no FROM work_order_evidence WHERE org_id=$1 AND work_order_id=$2 AND id=$3 AND visit_round=(SELECT visit_round FROM work_order WHERE org_id=$1 AND id=$2) FOR UPDATE`, p.OrgID, id, evidenceID).Scan(&mediaID, &itemID, &stage, &unit)
	if err == sql.ErrNoRows {
		return tx.Commit()
	}
	if err != nil {
		return err
	}
	if mediaID != req.PreviousMediaID {
		return httpx.E("EVIDENCE_CHANGED", "该凭证已被更正，请刷新后重试", 409)
	}
	if _, err = tx.ExecContext(ctx, `DELETE FROM work_order_evidence WHERE org_id=$1 AND work_order_id=$2 AND id=$3`, p.OrgID, id, evidenceID); err != nil {
		return err
	}
	note, _ := json.Marshal(map[string]any{"evidenceId": fmt.Sprint(evidenceID), "itemId": fmt.Sprint(itemID), "stage": stage, "unitNo": unit, "previousMediaId": fmt.Sprint(mediaID)})
	if _, err = tx.ExecContext(ctx, `INSERT INTO work_order_event(org_id,work_order_id,event_code,operator_type,operator_id,note) VALUES($1,$2,'EVIDENCE_REMOVED','WORKER',$3,$4)`, p.OrgID, id, p.SubjectID, string(note)); err != nil {
		return err
	}
	return tx.Commit()
}
