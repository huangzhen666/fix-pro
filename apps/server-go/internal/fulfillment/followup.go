package fulfillment

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/fixpro/server/internal/platform/auth"
	"github.com/fixpro/server/internal/platform/database"
	"github.com/fixpro/server/internal/platform/httpx"
	"strings"
	"time"
)

type FollowupRequest struct {
	WorkerID        int64     `json:"workerId"`
	AppointmentAt   time.Time `json:"appointmentAt"`
	AppointmentSlot string    `json:"appointmentSlot"`
	Note            string    `json:"note"`
	Version         int       `json:"version"`
}
type VisitHistory struct {
	Round           int        `json:"round"`
	WorkerName      string     `json:"workerName"`
	AppointmentAt   *time.Time `json:"appointmentAt,omitempty"`
	AppointmentSlot string     `json:"appointmentSlot"`
	Summary         string     `json:"summary"`
	Reason          string     `json:"reason"`
}

func (s *Service) visitHistory(ctx context.Context, org, id int64) ([]VisitHistory, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT h.visit_round,COALESCE(e.display_name,''),h.appointment_at,COALESCE(h.appointment_slot,''),COALESCE(h.summary,''),h.reason FROM work_order_visit_history h LEFT JOIN employee_account e ON e.org_id=h.org_id AND e.id=h.worker_id WHERE h.org_id=$1 AND h.work_order_id=$2 ORDER BY h.visit_round DESC`, org, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []VisitHistory{}
	for rows.Next() {
		var h VisitHistory
		if err = rows.Scan(&h.Round, &h.WorkerName, &h.AppointmentAt, &h.AppointmentSlot, &h.Summary, &h.Reason); err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

// ScheduleFollowup opens a new visit only after a documented customer/review issue.
// Current evidence remains immutable in the preceding round and cannot satisfy
// the new visit's required before/after evidence.
func (s *Service) ScheduleFollowup(ctx context.Context, p auth.Principal, id int64, req FollowupRequest) error {
	if p.Role != "ADMIN" {
		return httpx.E("FORBIDDEN", "无权安排再次上门", 403)
	}
	if strings.TrimSpace(req.Note) == "" || len([]rune(req.Note)) > 1000 {
		return httpx.E("REASON_REQUIRED", "请填写本次处理要求（最多1000字）", 400)
	}
	if !validAppointmentSlot(req.AppointmentSlot) || acceptanceExpired(req.AppointmentAt, req.AppointmentSlot, time.Now()) {
		return httpx.E("APPOINTMENT_SLOT_INVALID", "请选择有效的上门时间", 400)
	}
	tx, err := database.BeginTx(ctx, s.db)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var status string
	var version, round int
	var orderID int64
	err = tx.QueryRowContext(ctx, `SELECT status,version,visit_round,order_id FROM work_order WHERE org_id=$1 AND id=$2 FOR UPDATE`, p.OrgID, id).Scan(&status, &version, &round, &orderID)
	if err == sql.ErrNoRows {
		return httpx.E("WORK_ORDER_NOT_FOUND", "工单不存在", 404)
	}
	if err != nil {
		return err
	}
	if version != req.Version {
		return httpx.E("RESOURCE_VERSION_CONFLICT", "工单已更新，请刷新后重试", 409)
	}
	if status != WorkOrderReworkRequired && status != WorkOrderSecondVisitPending {
		return httpx.E("WORK_ORDER_STATUS_CONFLICT", "当前状态不能安排再次上门", 409)
	}
	// Lock the worker too, to serialize new follow-up appointments for that worker.
	var workerStatus string
	err = tx.QueryRowContext(ctx, `SELECT status FROM employee_account WHERE org_id=$1 AND id=$2 AND role='WORKER' FOR UPDATE`, p.OrgID, req.WorkerID).Scan(&workerStatus)
	if err == sql.ErrNoRows {
		return httpx.E("WORKER_DISABLED", "请选择可服务的师傅", 409)
	}
	if err != nil {
		return err
	}
	if workerStatus != "ACTIVE" {
		return httpx.E("WORKER_DISABLED", "请选择可服务的师傅", 409)
	}
	var required, matched, itemCount, missingMandatory int
	err = tx.QueryRowContext(ctx, `SELECT COUNT(DISTINCT r.skill_id),COUNT(DISTINCT a.skill_id),COUNT(DISTINCT wi.id),COUNT(DISTINCT CASE WHEN r.mandatory AND a.skill_id IS NULL THEN r.skill_id END) FROM work_order_item wi JOIN order_item oi ON oi.org_id=wi.org_id AND oi.id=wi.order_item_id LEFT JOIN service_sku_skill_requirement r ON r.org_id=oi.org_id AND r.sku_id=oi.sku_id LEFT JOIN worker_skill_assignment a ON a.org_id=wi.org_id AND a.worker_id=$3 AND a.skill_id=r.skill_id WHERE wi.org_id=$1 AND wi.work_order_id=$2`, p.OrgID, id, req.WorkerID).Scan(&required, &matched, &itemCount, &missingMandatory)
	if err != nil {
		return err
	}
	if missingMandatory > 0 || (itemCount > 1 && required != matched) {
		return httpx.E("WORKER_SKILL_INVALID", "师傅不具备此服务所需技能", 409)
	}
	var occupied bool
	err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM work_order WHERE org_id=$1 AND assignee_id=$2 AND (appointment_at AT TIME ZONE 'Asia/Shanghai')::date=($3::timestamptz AT TIME ZONE 'Asia/Shanghai')::date AND appointment_slot=$4 AND status NOT IN ('FINISHED','FINISHED_WITH_REVIEW_EXCEPTION','CANCELLED') AND id<>$5)`, p.OrgID, req.WorkerID, req.AppointmentAt, req.AppointmentSlot, id).Scan(&occupied)
	if err != nil {
		return err
	}
	if occupied {
		return httpx.E("APPOINTMENT_SLOT_OCCUPIED", "师傅该时间段已有安排", 409)
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO work_order_visit_history(org_id,work_order_id,visit_round,worker_id,appointment_at,appointment_slot,summary,reason) SELECT org_id,id,visit_round,assignee_id,appointment_at,appointment_slot,completion_summary,$3 FROM work_order WHERE org_id=$1 AND id=$2`, p.OrgID, id, strings.TrimSpace(req.Note))
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `UPDATE work_order SET status='PENDING_ACCEPT',visit_round=visit_round+1,assignee_id=$1,appointment_at=$2,appointment_slot=$3,review_note=$4,visit_status='OPEN',customer_acceptance_status='PENDING',customer_acceptance_source=NULL,customer_acceptance_at=NULL,internal_review_status='PENDING_QA',closure_status='OPEN',completion_outcome=NULL,completion_summary=NULL,accepted_at=NULL,arrived_at=NULL,started_at=NULL,completion_submitted_at=NULL,completion_submission_at=NULL,auto_accept_due_at=NULL,reviewed_at=NULL,customer_service_confirmation_id=NULL,closed_at=NULL,finished_at=NULL,version=version+1 WHERE org_id=$5 AND id=$6`, req.WorkerID, req.AppointmentAt, req.AppointmentSlot, strings.TrimSpace(req.Note), p.OrgID, id)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO work_order_assignment_history(org_id,work_order_id,to_assignee_id,to_appointment_at,event_code,operator_type,operator_id,operator_name,reason) VALUES($1,$2,$3,$4,'FOLLOWUP_SCHEDULED','ADMIN',$5,$6,$7)`, p.OrgID, id, req.WorkerID, req.AppointmentAt, p.SubjectID, p.Name, fmt.Sprintf("第%d次上门：%s", round+1, strings.TrimSpace(req.Note)))
	if err != nil {
		return err
	}
	if err = s.syncCustomerOrderStatus(ctx, tx, p.OrgID, orderID); err != nil {
		return err
	}
	return committed(ctx, tx, "work_order.followup_scheduled", p.OrgID, id, orderID, status, WorkOrderPendingAccept)
}
