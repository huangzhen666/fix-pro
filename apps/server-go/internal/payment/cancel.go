package payment

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/fixpro/server/internal/platform/auth"
	"github.com/fixpro/server/internal/platform/database"
	"github.com/fixpro/server/internal/platform/httpx"
)

// Both cancellation and receipt application lock the business order before payment rows.
// A real receipt arriving after cancellation remains accounted for by Apply's late-payment path.
func cancelLocked(ctx context.Context, tx *sql.Tx, p auth.Principal, id int64, reason, code string) error {
	if _, e := tx.ExecContext(ctx, `UPDATE customer_order SET status='CANCELLED',cancel_reason=$1,cancelled_at=now(),version=version+1 WHERE id=$2 AND org_id=$3`, reason, id, p.OrgID); e != nil {
		return e
	}
	if _, e := tx.ExecContext(ctx, `UPDATE payment_order SET status=CASE WHEN channel='MOCK' THEN 'CLOSED' ELSE status END,next_check_at=now(),updated_at=now() WHERE order_id=$1 AND org_id=$2 AND status='PENDING'`, id, p.OrgID); e != nil {
		return e
	}
	operator := "CUSTOMER"
	if code == "PAYMENT_EXPIRED" {
		operator = "SYSTEM"
	}
	if _, e := tx.ExecContext(ctx, `INSERT INTO order_status_history(org_id,order_id,from_status,to_status,event_code,operator_type,operator_id,operator_name,reason) VALUES($1,$2,'PENDING_CONFIRMATION','CANCELLED',$3,$4,$5,$6,$7)`, p.OrgID, id, code, operator, p.SubjectID, p.Name, reason); e != nil {
		return e
	}
	_, e := tx.ExecContext(ctx, `INSERT INTO audit_log(org_id,principal_id,action_code,resource_type,resource_id,detail_json) VALUES($1,$2,$3,'ORDER',$4,jsonb_build_object('reason',$5::text))`, p.OrgID, p.SubjectID, code, fmt.Sprint(id), reason)
	return e
}
func (s *Service) Cancel(ctx context.Context, p auth.Principal, id int64) error {
	if p.Role != "CUSTOMER" {
		return httpx.E("FORBIDDEN", "无权取消客户订单", 403)
	}
	tx, e := database.BeginTx(ctx, s.db)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	var owner, paid int64
	var status string
	e = tx.QueryRowContext(ctx, `SELECT customer_id,status,paid_amount FROM customer_order WHERE org_id=$1 AND id=$2 FOR UPDATE`, p.OrgID, id).Scan(&owner, &status, &paid)
	if e == sql.ErrNoRows || e == nil && owner != p.SubjectID {
		return httpx.E("ORDER_NOT_FOUND", "订单不存在", 404)
	}
	if e != nil {
		return e
	}
	if status == "CANCELLED" {
		return tx.Commit()
	}
	if paid > 0 {
		return httpx.E("ORDER_ALREADY_PAID", "订单已付款，请联系客服处理取消及退款", 409)
	}
	if status != "PENDING_CONFIRMATION" {
		return httpx.E("ORDER_NOT_CANCELLABLE", "订单已进入服务流程，不能直接取消", 409)
	}
	if e = cancelLocked(ctx, tx, p, id, "用户主动取消", "CUSTOMER_CANCELLED"); e != nil {
		return e
	}
	return tx.Commit()
}

// Called before customer order reads as well as by the background job, so expiry is
// authoritative even when no payment attempt was created or the minute job is delayed.
func (s *Service) ExpireDue(ctx context.Context, p auth.Principal) error {
	tx, e := database.BeginTx(ctx, s.db)
	if e != nil {
		return e
	}
	defer tx.Rollback()
	rows, e := tx.QueryContext(ctx, `SELECT id FROM customer_order WHERE org_id=$1 AND customer_id=$2 AND status='PENDING_CONFIRMATION' AND payment_required AND paid_amount=0 AND payment_expires_at<=now() ORDER BY id FOR UPDATE`, p.OrgID, p.SubjectID)
	if e != nil {
		return e
	}
	var ids []int64
	for rows.Next() {
		var id int64
		if e = rows.Scan(&id); e != nil {
			rows.Close()
			return e
		}
		ids = append(ids, id)
	}
	e = rows.Err()
	rows.Close()
	if e != nil {
		return e
	}
	for _, id := range ids {
		if e = cancelLocked(ctx, tx, p, id, "支付超时", "PAYMENT_EXPIRED"); e != nil {
			return e
		}
	}
	return tx.Commit()
}
func (s *Service) expireAllDue(ctx context.Context) error {
	rows, e := s.db.QueryContext(ctx, `SELECT DISTINCT org_id,customer_id FROM customer_order WHERE status='PENDING_CONFIRMATION' AND payment_required AND paid_amount=0 AND payment_expires_at<=now() LIMIT 100`)
	if e != nil {
		return e
	}
	var owners []auth.Principal
	for rows.Next() {
		var p auth.Principal
		if e = rows.Scan(&p.OrgID, &p.SubjectID); e != nil {
			rows.Close()
			return e
		}
		owners = append(owners, p)
	}
	e = rows.Err()
	rows.Close()
	if e != nil {
		return e
	}
	for _, p := range owners {
		if e = s.ExpireDue(ctx, p); e != nil {
			return e
		}
	}
	return nil
}

type OrderCounts struct {
	PendingAcceptance int64 `json:"pendingAcceptance"`
	PendingPayment    int64 `json:"pendingPayment"`
	PendingService    int64 `json:"pendingService"`
	InService         int64 `json:"inService"`
	PendingRating     int64 `json:"pendingRating"`
	Returned          int64 `json:"returned"`
}

func (s *Service) Counts(ctx context.Context, p auth.Principal) (OrderCounts, error) {
	var out OrderCounts
	e := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FILTER(WHERE status='PENDING_CONFIRMATION' AND payment_required AND paid_amount<total_amount),COUNT(*) FILTER(WHERE status='PENDING_CONFIRMATION' AND (NOT payment_required OR paid_amount>=total_amount)),COUNT(*) FILTER(WHERE status='FULFILLING'),COUNT(*) FILTER(WHERE status='COMPLETED' AND EXISTS(SELECT 1 FROM work_order rw JOIN completion_submission cs ON cs.org_id=rw.org_id AND cs.work_order_id=rw.id WHERE rw.org_id=o.org_id AND rw.order_id=o.id AND cs.attempt_no=(SELECT MAX(latest.attempt_no) FROM completion_submission latest WHERE latest.org_id=rw.org_id AND latest.work_order_id=rw.id) AND NOT EXISTS(SELECT 1 FROM customer_rating cr WHERE cr.org_id=rw.org_id AND cr.submission_id=cs.id))),COUNT(*) FILTER(WHERE status='CANCELLED' AND COALESCE(cancel_reason,'') NOT IN ('','用户主动取消','支付超时','支付超时或交易已关闭')) FROM customer_order o WHERE org_id=$1 AND customer_id=$2`, p.OrgID, p.SubjectID).Scan(&out.PendingPayment, &out.PendingService, &out.InService, &out.PendingRating, &out.Returned)
	if e == nil {
		e = s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM customer_order o WHERE o.org_id=$1 AND o.customer_id=$2 AND EXISTS(SELECT 1 FROM work_order w WHERE w.org_id=o.org_id AND w.order_id=o.id AND w.status IN ('WAITING_QA_AUDIT','WAITING_DIRECTOR_AUDIT','WAITING_ACCEPTANCE') AND w.customer_acceptance_status='PENDING')`, p.OrgID, p.SubjectID).Scan(&out.PendingAcceptance)
	}
	return out, e
}
