package fulfillment

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/fixpro/server/internal/platform/auth"
)

// Supplemental audit fixtures run only in the explicitly selected integration DB.
// Follow-up regressions verify that customer issues cannot be lost across reviews.
type supplementalFixture struct {
	db                        *sql.DB
	svc                       *Service
	ctx                       context.Context
	orderID, workID, workerID int64
	worker, admin, customer   auth.Principal
	stamp                     string
}

func supplementalOrder(t *testing.T, status, review string) *supplementalFixture {
	t.Helper()
	db := workerReturnDB(t)
	var databaseName string
	if err := db.QueryRow(`SELECT current_database()`).Scan(&databaseName); err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(databaseName, "_test") {
		t.Fatal("supplemental audit requires a dedicated _test database")
	}
	f := &supplementalFixture{db: db, svc: New(db, nil), ctx: context.Background(), stamp: fmt.Sprint(time.Now().UnixNano())}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(db.QueryRow(`INSERT INTO employee_account(org_id,username,display_name,password_hash,status,role) VALUES(1,$1,'补测师傅','test-only-unusable','ACTIVE','WORKER') RETURNING id`, "AUDIT-"+f.stamp).Scan(&f.workerID))
	t.Cleanup(func() {
		db.Exec(`UPDATE work_order SET customer_service_confirmation_id=NULL WHERE id=$1`, f.workID)
		for _, table := range []string{"customer_rating", "customer_acceptance", "internal_review", "customer_service_confirmation", "work_order_event", "work_order_assignment_history", "work_order_status_history", "completion_submission", "work_order_evidence", "work_order_item"} {
			db.Exec(`DELETE FROM `+table+` WHERE work_order_id=$1`, f.workID)
		}
		db.Exec(`DELETE FROM media_asset WHERE owner_type='WORK_ORDER' AND owner_id=$1`, f.workID)
		db.Exec(`DELETE FROM work_order WHERE id=$1`, f.workID)
		db.Exec(`DELETE FROM order_item WHERE order_id=$1`, f.orderID)
		db.Exec(`DELETE FROM order_status_history WHERE order_id=$1`, f.orderID)
		db.Exec(`DELETE FROM customer_order WHERE id=$1`, f.orderID)
		db.Exec(`DELETE FROM idempotency_record WHERE principal_type='WORKER' AND principal_id=$1`, f.workerID)
		db.Exec(`DELETE FROM employee_account WHERE id=$1`, f.workerID)
	})
	must(db.QueryRow(`INSERT INTO customer_order(org_id,order_no,customer_id,contact_name,contact_mobile,service_address,order_type,status,total_amount,paid_amount,item_count) VALUES(1,$1,1,'补测客户','18800001208','补测地址','REPAIR','FULFILLING',100,0,1) RETURNING id`, "AUDIT-O-"+f.stamp).Scan(&f.orderID))
	must(db.QueryRow(`INSERT INTO work_order(org_id,work_order_no,order_id,assignee_id,status,priority,appointment_at,appointment_slot,internal_review_status,customer_acceptance_status,closure_status,visit_status) VALUES(1,$1,$2,$3,$4,'NORMAL',$5,'10:00',$6,'PENDING','OPEN','COMPLETION_SUBMITTED') RETURNING id`, "AUDIT-W-"+f.stamp, f.orderID, f.workerID, status, time.Now().Add(72*time.Hour), review).Scan(&f.workID))
	must(db.QueryRow(`INSERT INTO completion_submission(org_id,work_order_id,attempt_no,worker_id,summary) VALUES(1,$1,1,$2,'补测完工说明') RETURNING id`, f.workID, f.workerID).Scan(new(int64)))
	f.worker = auth.Principal{OrgID: 1, SubjectID: f.workerID, Role: "WORKER", Name: "补测师傅"}
	f.admin = auth.Principal{OrgID: 1, SubjectID: 1, Role: "ADMIN", Name: "补测管理员"}
	f.customer = auth.Principal{OrgID: 1, SubjectID: 1, Role: "CUSTOMER", Name: "补测客户"}
	return f
}
func (f *supplementalFixture) version(t *testing.T) int {
	t.Helper()
	var v int
	if err := f.db.QueryRow(`SELECT version FROM work_order WHERE id=$1`, f.workID).Scan(&v); err != nil {
		t.Fatal(err)
	}
	return v
}
func (f *supplementalFixture) status(t *testing.T) string {
	t.Helper()
	var s string
	if err := f.db.QueryRow(`SELECT status FROM work_order WHERE id=$1`, f.workID).Scan(&s); err != nil {
		t.Fatal(err)
	}
	return s
}
func auditMust(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
func auditConflict(t *testing.T, err error, code string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), code) {
		t.Fatalf("want %s, got %v", code, err)
	}
}

func TestSupplementalReviewRejectionAndServiceConfirmation(t *testing.T) {
	for _, level := range []string{"QA", "DIRECTOR"} {
		for _, decision := range []string{"SECOND_VISIT_REQUIRED", "NO_SECOND_VISIT", "SUPPLEMENT_REQUIRED"} {
			t.Run(level+"/"+decision, func(t *testing.T) {
				status, review := WorkOrderWaitingQAAudit, "PENDING_QA"
				if level == "DIRECTOR" {
					status, review = WorkOrderWaitingDirectorAudit, "PENDING_DIRECTOR"
				}
				f := supplementalOrder(t, status, review)
				auditConflict(t, f.svc.InternalReview(f.ctx, f.admin, f.workID, level, ReviewLevelRequest{Decision: "REJECT", Version: f.version(t)}), "REASON_REQUIRED")
				auditMust(t, f.svc.InternalReview(f.ctx, f.admin, f.workID, level, ReviewLevelRequest{Decision: "REJECT", Note: "补测发现漏水未解决", Version: f.version(t)}))
				if f.status(t) != WorkOrderWaitingCustomerService {
					t.Fatal("rejection did not go to customer service")
				}
				auditMust(t, f.svc.CustomerServiceConfirmation(f.ctx, f.admin, f.workID, ServiceConfirmationRequest{Decision: decision, Note: "补测客服已沟通", Version: f.version(t)}))
				want := WorkOrderSecondVisitPending
				if decision == "NO_SECOND_VISIT" {
					want = WorkOrderFinishedReviewException
				}
				if decision == "SUPPLEMENT_REQUIRED" {
					want = WorkOrderInService
				}
				if f.status(t) != want {
					t.Fatalf("want %s got %s", want, f.status(t))
				}
				if decision == "SECOND_VISIT_REQUIRED" {
					auditConflict(t, f.svc.WorkerCommand(f.ctx, f.worker, f.workID, "START", RejectRequest{Version: f.version(t)}, "audit-start-"+f.stamp), "WORK_ORDER_STATUS_CONFLICT")
					auditConflict(t, f.svc.WorkerReschedule(f.ctx, f.worker, f.workID, WorkerRescheduleRequest{AppointmentAt: time.Now().Add(96 * time.Hour), AppointmentSlot: "14:00", CommunicationConfirmed: true, Version: f.version(t)}), "WORK_ORDER_STATUS_CONFLICT")
					auditMust(t, f.svc.ScheduleFollowup(f.ctx, f.admin, f.workID, FollowupRequest{WorkerID: f.workerID, AppointmentAt: time.Now().Add(96 * time.Hour), AppointmentSlot: "14:00", Note: "已确认再次处理漏水", Version: f.version(t)}))
					if f.status(t) != WorkOrderPendingAccept {
						t.Fatal("followup did not reach worker acceptance")
					}
				}
			})
		}
	}
}
func TestSupplementalCustomerRejectionAndParallelReviewAudit(t *testing.T) {
	f := supplementalOrder(t, WorkOrderWaitingQAAudit, "PENDING_QA")
	auditConflict(t, f.svc.CustomerAcceptance(f.ctx, f.customer, f.workID, AcceptanceRequest{Decision: "REJECT", Version: f.version(t)}), "REASON_REQUIRED")
	auditMust(t, f.svc.CustomerAcceptance(f.ctx, f.customer, f.workID, AcceptanceRequest{Decision: "REJECT", Reason: "补测客户仍发现漏水", Version: f.version(t)}))
	if f.status(t) != WorkOrderReworkRequired {
		t.Fatal("customer rejection not retained")
	}
	view, err := f.svc.WorkerWorkOrder(f.ctx, f.worker, f.workID)
	auditMust(t, err)
	if view.ReviewNote != "补测客户仍发现漏水" {
		t.Fatalf("missing rejection reason %q", view.ReviewNote)
	}
	auditConflict(t, f.svc.WorkerCommand(f.ctx, f.worker, f.workID, "START", RejectRequest{Version: f.version(t)}, "audit-rework-"+f.stamp), "WORK_ORDER_STATUS_CONFLICT")
	// The dispatch UI must still know which internal review remains pending.
	queue, err := f.svc.WorkOrders(f.ctx, 1, WorkOrderReworkRequired, 0, "AUDIT-W-"+f.stamp, "", 1, 20)
	auditMust(t, err)
	foundPendingReview := false
	for _, row := range queue.Items {
		if row.ID == fmt.Sprint(f.workID) && row.InternalReviewStatus == "PENDING_QA" {
			foundPendingReview = true
		}
	}
	if !foundPendingReview {
		t.Fatal("customer rejection hid pending internal review")
	}
	// Review may advance internally, but the customer issue must remain actionable.
	auditMust(t, f.svc.InternalReview(f.ctx, f.admin, f.workID, "QA", ReviewLevelRequest{Decision: "APPROVE", Version: f.version(t)}))
	if f.status(t) != WorkOrderReworkRequired {
		t.Fatal("internal approval lost customer rework request")
	}
	auditMust(t, f.svc.InternalReview(f.ctx, f.admin, f.workID, "DIRECTOR", ReviewLevelRequest{Decision: "APPROVE", Version: f.version(t)}))
	if f.status(t) != WorkOrderReworkRequired {
		t.Fatal("director approval lost customer issue")
	}
	view, err = f.svc.WorkerWorkOrder(f.ctx, f.worker, f.workID)
	auditMust(t, err)
	if view.ReviewNote != "补测客户仍发现漏水" {
		t.Fatal("internal review lost customer problem description")
	}
	page, err := f.svc.WorkOrders(f.ctx, 1, "followup", 0, "AUDIT-W-"+f.stamp, "", 1, 20)
	auditMust(t, err)
	if len(page.Items) != 1 || page.Items[0].ReviewNote != "补测客户仍发现漏水" {
		t.Fatal("dispatch queue missing customer issue")
	}

}
func TestSupplementalWorkerRescheduleAndReturn(t *testing.T) {
	f := supplementalOrder(t, WorkOrderPendingAccept, "PENDING_QA")
	req := WorkerRescheduleRequest{AppointmentAt: time.Now().Add(96 * time.Hour), AppointmentSlot: "14:00", Version: f.version(t)}
	auditConflict(t, f.svc.WorkerReschedule(f.ctx, f.worker, f.workID, req), "COMMUNICATION_CONFIRMATION_REQUIRED")
	req.CommunicationConfirmed = true
	req.AppointmentSlot = "20:00"
	auditConflict(t, f.svc.WorkerReschedule(f.ctx, f.worker, f.workID, req), "APPOINTMENT_SLOT_INVALID")
	req.AppointmentSlot = "14:00"
	auditMust(t, f.svc.WorkerReschedule(f.ctx, f.worker, f.workID, req))
	auditConflict(t, f.svc.WorkerReschedule(f.ctx, f.worker, f.workID, req), "RESOURCE_VERSION_CONFLICT")
	auditConflict(t, f.svc.WorkerReturn(f.ctx, f.worker, f.workID, f.version(t), ""), "REASON_REQUIRED")
	auditMust(t, f.svc.WorkerReturn(f.ctx, f.worker, f.workID, f.version(t), "补测退回调度"))
	if f.status(t) != WorkOrderPendingDispatch {
		t.Fatal("return did not restore dispatch")
	}
	var assignee sql.NullInt64
	var slot string
	auditMust(t, f.db.QueryRow(`SELECT assignee_id,appointment_slot FROM work_order WHERE id=$1`, f.workID).Scan(&assignee, &slot))
	if assignee.Valid || slot != "14:00" {
		t.Fatal("return lost appointment or retained assignee")
	}
	auditMust(t, f.svc.assign(f.ctx, f.admin, f.workID, f.workerID, req.AppointmentAt, req.AppointmentSlot, "", "ASSIGNED", f.version(t), false))
	if f.status(t) != WorkOrderPendingAccept {
		t.Fatal("redispatch failed")
	}
	// The admin path must enforce the same daytime-only rule.
	auditConflict(t, f.svc.Reschedule(f.ctx, f.admin, f.workID, RescheduleRequest{AppointmentAt: req.AppointmentAt, AppointmentSlot: "20:00", Version: f.version(t)}), "APPOINTMENT_SLOT_INVALID")
	t.Log("PASS: communication guard, both roles reject evening, stale version, return preserves appointment and redispatch")
}

func TestFollowupRoundRequiresFreshEvidenceAndCompletes(t *testing.T) {
	f := supplementalOrder(t, WorkOrderWaitingQAAudit, "PENDING_QA")
	var oi, wi int64
	auditMust(t, f.db.QueryRow(`INSERT INTO order_item(org_id,order_id,sku_id,sku_version,sku_code_snapshot,sku_name_snapshot,unit_snapshot,service_description_snapshot,demand_description,unit_price,quantity,subtotal_amount) VALUES(1,$1,1,1,'ROUND','再次上门测试','次','说明','',100,1,100) RETURNING id`, f.orderID).Scan(&oi))
	auditMust(t, f.db.QueryRow(`INSERT INTO work_order_item(org_id,work_order_id,order_item_id,quantity) VALUES(1,$1,$2,1) RETURNING id`, f.workID, oi).Scan(&wi))
	media := func() int64 {
		t.Helper()
		var id int64
		auditMust(t, f.db.QueryRow(`INSERT INTO media_asset(org_id,owner_type,owner_id,purpose,media_type,original_name,object_key,content_type,size_bytes,status) VALUES(1,'WORK_ORDER',$1,'WORK_ORDER_EVIDENCE','IMAGE','test.png',$2,'image/png',1,'READY') RETURNING id`, f.workID, fmt.Sprintf("round-%s-%d", f.stamp, time.Now().UnixNano())).Scan(&id))
		return id
	}
	oldBefore, oldAfter := media(), media()
	for stage, id := range map[string]int64{"BEFORE": oldBefore, "AFTER": oldAfter} {
		_, err := f.db.Exec(`INSERT INTO work_order_evidence(org_id,work_order_id,media_id,stage,work_order_item_id,unit_no,customer_visible,uploaded_by) VALUES(1,$1,$2,$3,$4,1,true,$5)`, f.workID, id, stage, wi, f.workerID)
		auditMust(t, err)
	}
	// The same work order can be returned to customer service more than once:
	// supplement after QA rejection, then revisit after director rejection.
	auditMust(t, f.svc.InternalReview(f.ctx, f.admin, f.workID, "QA", ReviewLevelRequest{Decision: "REJECT", Note: "补充处理说明", Version: f.version(t)}))
	auditMust(t, f.svc.CustomerServiceConfirmation(f.ctx, f.admin, f.workID, ServiceConfirmationRequest{Decision: "SUPPLEMENT_REQUIRED", Note: "补充说明后重提", Version: f.version(t)}))
	auditMust(t, f.svc.SubmitCompletion(f.ctx, f.worker, f.workID, CompletionRequest{CompletionSummary: "已补充第一次处理结果", Version: f.version(t)}, "repeat-cs-"+f.stamp))
	auditMust(t, f.svc.InternalReview(f.ctx, f.admin, f.workID, "QA", ReviewLevelRequest{Decision: "APPROVE", Version: f.version(t)}))
	auditMust(t, f.svc.InternalReview(f.ctx, f.admin, f.workID, "DIRECTOR", ReviewLevelRequest{Decision: "REJECT", Note: "需要再次检查", Version: f.version(t)}))
	auditMust(t, f.svc.CustomerServiceConfirmation(f.ctx, f.admin, f.workID, ServiceConfirmationRequest{Decision: "SECOND_VISIT_REQUIRED", Note: "已确认再次上门", Version: f.version(t)}))
	var decisionCount int
	auditMust(t, f.db.QueryRow(`SELECT COUNT(*) FROM customer_service_confirmation WHERE work_order_id=$1`, f.workID).Scan(&decisionCount))
	if decisionCount != 2 {
		t.Fatal("repeated customer-service decisions lost history")
	}
	req := FollowupRequest{WorkerID: f.workerID, AppointmentAt: time.Now().Add(96 * time.Hour), AppointmentSlot: "14:00", Note: "再次检查并试水", Version: f.version(t)}
	auditMust(t, f.svc.ScheduleFollowup(f.ctx, f.admin, f.workID, req))
	auditConflict(t, f.svc.ScheduleFollowup(f.ctx, f.admin, f.workID, req), "RESOURCE_VERSION_CONFLICT")
	view, err := f.svc.WorkerWorkOrder(f.ctx, f.worker, f.workID)
	auditMust(t, err)
	if view.VisitRound != 2 || len(view.Visits) != 1 || view.Items[0].EvidencePairs[0].Before != nil || len(view.Evidence) != 2 {
		t.Fatalf("incorrect round isolation: %+v", view)
	}
	// Old completion records cannot be reviewed as the new visit.
	auditConflict(t, f.svc.InternalReview(f.ctx, f.admin, f.workID, "QA", ReviewLevelRequest{Decision: "APPROVE", Version: f.version(t)}), "WORK_ORDER_STATUS_CONFLICT")
	for _, command := range []string{"ACCEPT", "ARRIVE", "START"} {
		auditMust(t, f.svc.WorkerCommand(f.ctx, f.worker, f.workID, command, RejectRequest{Version: f.version(t)}, "round-"+f.stamp+command))
	}
	completion := CompletionRequest{CompletionSummary: "再次维修后试水正常", Version: f.version(t)}
	auditConflict(t, f.svc.SubmitCompletion(f.ctx, f.worker, f.workID, completion, "round-missing-"+f.stamp), "COMPLETION_EVIDENCE_INCOMPLETE")
	for _, stage := range []string{"BEFORE", "AFTER"} {
		auditMust(t, f.svc.BindEvidence(f.ctx, f.worker, f.workID, EvidenceRequest{MediaID: media(), Stage: stage, WorkOrderItemID: wi, UnitNo: 1, Version: f.version(t)}))
	}
	completion.Version = f.version(t)
	auditMust(t, f.svc.SubmitCompletion(f.ctx, f.worker, f.workID, completion, "round-complete-"+f.stamp))
	for _, level := range []string{"QA", "DIRECTOR"} {
		auditMust(t, f.svc.InternalReview(f.ctx, f.admin, f.workID, level, ReviewLevelRequest{Decision: "APPROVE", Version: f.version(t)}))
	}
	auditMust(t, f.svc.CustomerAcceptance(f.ctx, f.customer, f.workID, AcceptanceRequest{Decision: "ACCEPT", Version: f.version(t)}))
	if f.status(t) != WorkOrderFinished {
		t.Fatal("follow-up did not finish")
	}
	detail, err := f.svc.CustomerOrder(f.ctx, f.customer, f.orderID)
	auditMust(t, err)
	if detail.Status != OrderCompleted || len(detail.WorkOrders[0].Evidence) != 4 || len(detail.WorkOrders[0].Visits) != 1 {
		t.Fatal("customer history or final status missing")
	}
	var firstCount, secondCount int
	auditMust(t, f.db.QueryRow(`SELECT COUNT(*) FILTER(WHERE visit_round=1),COUNT(*) FILTER(WHERE visit_round=2) FROM work_order_evidence WHERE work_order_id=$1`, f.workID).Scan(&firstCount, &secondCount))
	if firstCount != 2 || secondCount != 2 {
		t.Fatal("previous evidence changed or new evidence missing")
	}
}

func TestFollowupRejectsUnauthorizedStaleAndOccupiedRequests(t *testing.T) {
	f := supplementalOrder(t, WorkOrderReworkRequired, "PENDING_QA")
	req := FollowupRequest{WorkerID: f.workerID, AppointmentAt: time.Now().Add(96 * time.Hour), AppointmentSlot: "14:00", Note: "重新处理漏水", Version: f.version(t)}
	auditConflict(t, f.svc.ScheduleFollowup(f.ctx, f.worker, f.workID, req), "FORBIDDEN")
	otherOrg := f.admin
	otherOrg.OrgID = 999999
	auditConflict(t, f.svc.ScheduleFollowup(f.ctx, otherOrg, f.workID, req), "WORK_ORDER_NOT_FOUND")
	empty := req
	empty.Note = ""
	auditConflict(t, f.svc.ScheduleFollowup(f.ctx, f.admin, f.workID, empty), "REASON_REQUIRED")
	stale := req
	stale.Version++
	auditConflict(t, f.svc.ScheduleFollowup(f.ctx, f.admin, f.workID, stale), "RESOURCE_VERSION_CONFLICT")
	occupied := supplementalOrder(t, WorkOrderPendingArrival, "PENDING_QA")
	_, err := f.db.Exec(`UPDATE work_order SET assignee_id=$1,appointment_at=$2,appointment_slot=$3 WHERE id=$4`, f.workerID, req.AppointmentAt, req.AppointmentSlot, occupied.workID)
	auditMust(t, err)
	auditConflict(t, f.svc.ScheduleFollowup(f.ctx, f.admin, f.workID, req), "APPOINTMENT_SLOT_OCCUPIED")
	if f.status(t) != WorkOrderReworkRequired {
		t.Fatal("failed request mutated original work order")
	}
}

func TestCompletedServiceIssueCanReturnToDispatch(t *testing.T) {
	f := supplementalOrder(t, WorkOrderFinished, "APPROVED")
	_, err := f.db.Exec(`UPDATE customer_order SET status='COMPLETED' WHERE id=$1`, f.orderID)
	auditMust(t, err)
	other := f.customer
	other.SubjectID += 100
	auditConflict(t, f.svc.createSupport(f.ctx, other, f.orderID, "AFTER_SALE", f.workID, "非订单客户的反馈"), "ORDER_NOT_FOUND")
	auditMust(t, f.svc.createSupport(f.ctx, f.customer, f.orderID, "AFTER_SALE", f.workID, "服务完成后又发现漏水"))
	auditMust(t, f.svc.createSupport(f.ctx, f.customer, f.orderID, "AFTER_SALE", f.workID, "重复提交"))
	records, err := f.svc.supportRequests(f.ctx, 1, f.orderID)
	auditMust(t, err)
	if len(records) != 1 || records[0].Reason != "服务完成后又发现漏水" {
		t.Fatalf("support history %+v", records)
	}
	auditMust(t, f.svc.handleSupport(f.ctx, f.admin, f.orderID, parseID(records[0].ID), "FOLLOWUP", "已沟通安排再次检查"))
	if f.status(t) != WorkOrderReworkRequired {
		t.Fatal("follow-up was not queued")
	}
	auditMust(t, f.svc.ScheduleFollowup(f.ctx, f.admin, f.workID, FollowupRequest{WorkerID: f.workerID, AppointmentAt: time.Now().Add(72 * time.Hour), AppointmentSlot: "14:00", Note: "再次确认漏水原因", Version: f.version(t)}))
	if f.status(t) != WorkOrderPendingAccept {
		t.Fatal("follow-up not assigned")
	}
}

func TestExpiredUnacceptedAppointmentReturnsToDispatch(t *testing.T) {
	f := supplementalOrder(t, WorkOrderPendingAccept, "PENDING_QA")
	_, err := f.db.Exec(`UPDATE work_order SET appointment_at=now()-interval '2 days' WHERE id=$1`, f.workID)
	auditMust(t, err)
	page, err := f.svc.WorkOrders(f.ctx, 1, "accept-soon", 0, "AUDIT-W-"+f.stamp, "", 1, 20)
	auditMust(t, err)
	if page.Total != 1 {
		t.Fatalf("urgent queue total %d", page.Total)
	}
	auditMust(t, f.svc.autoRecallUnstartedWorkOrder(f.ctx, 1, f.workID))
	page, err = f.svc.WorkOrders(f.ctx, 1, "expired-visit", 0, "AUDIT-W-"+f.stamp, "", 1, 20)
	auditMust(t, err)
	if page.Total != 1 || page.Items[0].AssigneeID != "" {
		t.Fatalf("reschedule queue %+v", page)
	}
}
