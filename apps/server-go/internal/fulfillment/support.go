package fulfillment

import (
	"context"
	"database/sql"
	"net/http"
	"strings"
	"time"

	"github.com/fixpro/server/internal/platform/auth"
	"github.com/fixpro/server/internal/platform/database"
	"github.com/fixpro/server/internal/platform/httpx"
)

type supportRequest struct {
	ID          string    `json:"id"`
	WorkOrderID string    `json:"workOrderId,omitempty"`
	Kind        string    `json:"kind"`
	Status      string    `json:"status"`
	Reason      string    `json:"reason"`
	Response    string    `json:"response,omitempty"`
	CreatedAt   time.Time `json:"createdAt"`
}

func (s *Service) supportRequests(ctx context.Context, org, order int64) ([]supportRequest, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id::text,COALESCE(work_order_id::text,''),kind,status,reason,COALESCE(response,''),created_at
 FROM order_support_request WHERE org_id=$1 AND order_id=$2 ORDER BY id DESC`, org, order)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []supportRequest{}
	for rows.Next() {
		var x supportRequest
		if err = rows.Scan(&x.ID, &x.WorkOrderID, &x.Kind, &x.Status, &x.Reason, &x.Response, &x.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

func (h *Handler) OrderSupport(w http.ResponseWriter, r *http.Request) {
	p, _ := auth.From(r.Context())
	id := parseID(r.PathValue("id"))
	if id <= 0 {
		httpx.Failure(w, r, httpx.E("VALIDATION_ERROR", "订单编号无效", 400))
		return
	}
	if r.Method == http.MethodGet {
		rows, err := h.service.supportRequests(r.Context(), p.OrgID, id)
		if err != nil {
			httpx.Failure(w, r, err)
			return
		}
		httpx.Success(w, r, rows)
		return
	}
	var req struct {
		Kind        string `json:"kind"`
		WorkOrderID string `json:"workOrderId"`
		Reason      string `json:"reason"`
		RequestID   string `json:"requestId"`
		Decision    string `json:"decision"`
	}
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.Failure(w, r, err)
		return
	}
	note := strings.TrimSpace(req.Reason)
	if note == "" || len([]rune(note)) > 512 {
		httpx.Failure(w, r, httpx.E("REASON_REQUIRED", "请填写原因（最多512字）", 400))
		return
	}
	var err error
	switch p.Role {
	case "CUSTOMER":
		err = h.service.createSupport(r.Context(), p, id, req.Kind, parseID(req.WorkOrderID), note)
	case "ADMIN":
		err = h.service.handleSupport(r.Context(), p, id, parseID(req.RequestID), req.Decision, note)
	default:
		err = httpx.E("FORBIDDEN", "无权处理服务问题", 403)
	}
	if err != nil {
		httpx.Failure(w, r, err)
		return
	}
	httpx.Success(w, r, map[string]bool{"updated": true})
}

func (s *Service) createSupport(ctx context.Context, p auth.Principal, id int64, kind string, workID int64, note string) error {
	tx, err := database.BeginTx(ctx, s.db)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var status string
	var paid, refunded int64
	err = tx.QueryRowContext(ctx, `SELECT status,paid_amount,refunded_amount FROM customer_order WHERE org_id=$1 AND id=$2 AND customer_id=$3 FOR UPDATE`, p.OrgID, id, p.SubjectID).Scan(&status, &paid, &refunded)
	if err == sql.ErrNoRows {
		return httpx.E("ORDER_NOT_FOUND", "订单不存在", 404)
	}
	if err != nil {
		return err
	}
	var target any
	switch kind {
	case "CANCEL":
		if !canCancelOrder(status) || paid <= 0 || refunded >= paid {
			return httpx.E("ORDER_STATUS_CONFLICT", "当前订单无法申请取消，请查看服务进度", 409)
		}
		var started bool
		if err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM work_order WHERE org_id=$1 AND order_id=$2
   AND (visit_round>1 OR status NOT IN ('PENDING_DISPATCH','PENDING_ACCEPT','PENDING_ARRIVAL','ARRIVED')))`, p.OrgID, id).Scan(&started); err != nil {
			return err
		}
		if started {
			return httpx.E("ORDER_STATUS_CONFLICT", "已有服务开始，请在服务结果中反馈问题", 409)
		}
	case "AFTER_SALE":
		var eligible bool
		if err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM work_order WHERE org_id=$1 AND order_id=$2 AND id=$3 AND status IN ('FINISHED','FINISHED_WITH_REVIEW_EXCEPTION'))`, p.OrgID, id, workID).Scan(&eligible); err != nil {
			return err
		}
		if !eligible {
			return httpx.E("ORDER_STATUS_CONFLICT", "请在已结束的服务记录中提交问题", 409)
		}
		target = workID
	default:
		return httpx.E("VALIDATION_ERROR", "请选择有效的处理类型", 400)
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO order_support_request(org_id,order_id,work_order_id,kind,reason)
 VALUES($1,$2,$3,$4,$5) ON CONFLICT DO NOTHING`, p.OrgID, id, target, kind, note); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Service) handleSupport(ctx context.Context, p auth.Principal, orderID, requestID int64, decision, note string) error {
	tx, err := database.BeginTx(ctx, s.db)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var kind, state string
	var workID sql.NullInt64
	err = tx.QueryRowContext(ctx, `SELECT kind,status,work_order_id FROM order_support_request WHERE org_id=$1 AND order_id=$2 AND id=$3 FOR UPDATE`, p.OrgID, orderID, requestID).Scan(&kind, &state, &workID)
	if err == sql.ErrNoRows {
		return httpx.E("SUPPORT_NOT_FOUND", "处理记录不存在", 404)
	}
	if err != nil {
		return err
	}
	if state != "PENDING" {
		return httpx.E("SUPPORT_ALREADY_HANDLED", "该申请已处理，请刷新", 409)
	}
	next := "RESOLVED"
	switch {
	case kind == "CANCEL" && decision == "REJECT":
		next = "REJECTED"
	case kind == "AFTER_SALE" && decision == "RESOLVE":
	case kind == "AFTER_SALE" && decision == "FOLLOWUP" && workID.Valid:
		var previous string
		if err = tx.QueryRowContext(ctx, `SELECT status FROM work_order WHERE org_id=$1 AND id=$2 AND order_id=$3 FOR UPDATE`, p.OrgID, workID.Int64, orderID).Scan(&previous); err != nil {
			return err
		}
		if previous != WorkOrderFinished && previous != WorkOrderFinishedReviewException {
			return httpx.E("WORK_ORDER_STATUS_CONFLICT", "当前服务已进入处理，请查看最新状态", 409)
		}
		if _, err = tx.ExecContext(ctx, `UPDATE work_order SET status='REWORK_REQUIRED',closure_status='SECOND_VISIT_PENDING',review_note=$1,version=version+1 WHERE org_id=$2 AND id=$3`, note, p.OrgID, workID.Int64); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, `INSERT INTO work_order_status_history(org_id,work_order_id,from_status,to_status,event_code,operator_type,operator_id,operator_name,reason) VALUES($1,$2,$3,'REWORK_REQUIRED','AFTER_SALE_FOLLOWUP','ADMIN',$4,$5,$6)`, p.OrgID, workID.Int64, previous, p.SubjectID, p.Name, note); err != nil {
			return err
		}
		if err = s.syncCustomerOrderStatus(ctx, tx, p.OrgID, orderID); err != nil {
			return err
		}
		next = "APPROVED"
	default:
		return httpx.E("VALIDATION_ERROR", "请选择有效的处理方式", 400)
	}
	if _, err = tx.ExecContext(ctx, `UPDATE order_support_request SET status=$1,response=$2,operator_id=$3,handled_at=now() WHERE id=$4`, next, note, p.SubjectID, requestID); err != nil {
		return err
	}
	return tx.Commit()
}
