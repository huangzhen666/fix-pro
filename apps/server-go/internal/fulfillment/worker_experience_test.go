package fulfillment

import (
	"bytes"
	"context"
	"fmt"
	"mime/multipart"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/fixpro/server/internal/media"
	"github.com/fixpro/server/internal/platform/auth"
)

func TestWorkerEvidenceCorrectionAndOverview(t *testing.T) {
	db := workerReturnDB(t)
	ctx := context.Background()
	stamp := fmt.Sprint(time.Now().UnixNano())
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	var oid, oiid, wid, wiid int64
	must(db.QueryRow(`INSERT INTO customer_order(org_id,order_no,customer_id,contact_name,contact_mobile,service_address,order_type,status,total_amount,paid_amount,item_count) VALUES(1,$1,1,'凭证测试','13800138000','检索测试街道','REPAIR','FULFILLING',100,0,1) RETURNING id`, "UX-O-"+stamp).Scan(&oid))
	// Register cleanup immediately, so failed fixture setup leaves no test data.
	t.Cleanup(func() {
		db.Exec(`DELETE FROM work_order_event WHERE work_order_id=$1`, wid)
		db.Exec(`DELETE FROM work_order_status_history WHERE work_order_id=$1`, wid)
		db.Exec(`DELETE FROM internal_review WHERE work_order_id=$1`, wid)
		db.Exec(`DELETE FROM work_order_evidence WHERE work_order_id=$1`, wid)
		db.Exec(`DELETE FROM media_asset WHERE owner_type='WORK_ORDER' AND owner_id=$1`, wid)
		db.Exec(`DELETE FROM work_order_item WHERE work_order_id=$1`, wid)
		db.Exec(`DELETE FROM work_order WHERE order_id=$1`, oid)
		db.Exec(`DELETE FROM order_item WHERE id=$1`, oiid)
		db.Exec(`DELETE FROM customer_order WHERE id=$1`, oid)
	})
	must(db.QueryRow(`INSERT INTO order_item(org_id,order_id,sku_id,sku_version,sku_code_snapshot,sku_name_snapshot,unit_snapshot,service_description_snapshot,demand_description,unit_price,quantity,subtotal_amount) VALUES(1,$1,1,1,'UX','凭证交互服务','次','服务说明','',100,1,100) RETURNING id`, oid).Scan(&oiid))
	must(db.QueryRow(`INSERT INTO work_order(org_id,work_order_no,order_id,assignee_id,status,priority,appointment_at,appointment_slot) VALUES(1,$1,$2,999997,'ARRIVED','NORMAL',$3,'08:00') RETURNING id`, "UX-W-"+stamp, oid, time.Now().Add(48*time.Hour)).Scan(&wid))
	must(db.QueryRow(`INSERT INTO work_order_item(org_id,work_order_id,order_item_id,quantity) VALUES(1,$1,$2,1) RETURNING id`, wid, oiid).Scan(&wiid))
	createMedia := func(owner int64, kind string) int64 {
		t.Helper()
		var id int64
		must(db.QueryRow(`INSERT INTO media_asset(org_id,owner_type,owner_id,purpose,media_type,original_name,object_key,content_type,size_bytes,status) VALUES(1,'WORK_ORDER',$1,'WORK_ORDER_EVIDENCE',$2,'test-file',$3,$4,1,'READY') RETURNING id`, owner, kind, fmt.Sprintf("ux-%s-%d", stamp, time.Now().UnixNano()), map[string]string{"IMAGE": "image/png", "VIDEO": "video/mp4"}[kind]).Scan(&id))
		return id
	}
	svc := New(db, nil)
	worker := auth.Principal{OrgID: 1, SubjectID: 999997, Role: "WORKER", Name: "交互测试"}
	image := createMedia(wid, "IMAGE")
	video := createMedia(wid, "VIDEO")
	replacement := createMedia(wid, "IMAGE")
	req := EvidenceRequest{Stage: "BEFORE", WorkOrderItemID: wiid, UnitNo: 1, MediaID: image}
	must(svc.BindEvidence(ctx, worker, wid, req))
	must(svc.BindEvidence(ctx, worker, wid, req)) // retry is idempotent
	req.MediaID = video
	req.UnitNo = 2
	must(svc.BindEvidence(ctx, worker, wid, req))
	view, err := svc.WorkerWorkOrder(ctx, worker, wid)
	must(err)
	if view.Items[0].EvidencePairs[1].Before.MediaType != "VIDEO" {
		t.Fatal("video kind missing from worker gallery")
	}
	eid := parseID(view.Items[0].EvidencePairs[0].Before.ID)
	correct := ReplaceEvidenceRequest{MediaID: replacement, PreviousMediaID: image, Version: view.Version}
	must(svc.ReplaceEvidence(ctx, worker, wid, eid, correct))
	must(svc.ReplaceEvidence(ctx, worker, wid, eid, correct))
	var events int
	must(db.QueryRow(`SELECT COUNT(*) FROM work_order_event WHERE work_order_id=$1 AND event_code='EVIDENCE_REPLACED'`, wid).Scan(&events))
	if events != 1 {
		t.Fatalf("retry duplicated correction audit: %d", events)
	}
	var status string
	must(db.QueryRow(`SELECT status FROM media_asset WHERE id=$1`, image).Scan(&status))
	if status != "READY" {
		t.Fatal("old media removed")
	}
	mediaService, err := media.New(db, t.TempDir())
	must(err)
	var content bytes.Buffer
	writer := multipart.NewWriter(&content)
	part, e := writer.CreateFormFile("file", "proof.mp4")
	must(e)
	_, e = part.Write([]byte("xxxxftypisomxxxxxxxx"))
	must(e)
	must(writer.Close())
	uploadRequest := httptest.NewRequest("POST", "/upload", &content)
	uploadRequest.Header.Set("Content-Type", writer.FormDataContentType())
	must(uploadRequest.ParseMultipartForm(1 << 20))
	uploaded, e := mediaService.UploadWorkOrder(ctx, worker, wid, uploadRequest.MultipartForm.File["file"][0])
	must(e)
	if uploaded.MediaType != "VIDEO" {
		t.Fatal("work-order uploader rejected video")
	}

	if err = mediaService.Delete(ctx, image, auth.Principal{OrgID: 1, Role: "ADMIN"}); err == nil || !strings.Contains(err.Error(), "MEDIA_ACCESS_DENIED") {
		t.Fatalf("audit asset became deletable: %v", err)
	}
	// An old view cannot overwrite a newer correction.
	if err = svc.ReplaceEvidence(ctx, worker, wid, eid, ReplaceEvidenceRequest{MediaID: image, PreviousMediaID: image, Version: view.Version}); err == nil || !strings.Contains(err.Error(), "EVIDENCE_CHANGED") {
		t.Fatal("stale correction accepted", err)
	}
	if err = svc.ReplaceEvidence(ctx, auth.Principal{OrgID: 1, SubjectID: 999996, Role: "WORKER"}, wid, eid, correct); err == nil {
		t.Fatal("other worker corrected evidence")
	}
	if err = svc.ReplaceEvidence(ctx, worker, wid, eid, ReplaceEvidenceRequest{MediaID: image, PreviousMediaID: replacement, Version: view.Version + 1}); err == nil {
		t.Fatal("stale work-order version accepted")
	}
	page, err := svc.WorkOrders(ctx, 1, "arrival", 999997, "检索测试街道", "", 1, 100)
	must(err)
	found := false
	for _, item := range page.Items {
		if parseID(item.ID) == wid {
			found = true
			if item.ServiceTitle != "凭证交互服务" {
				t.Fatal("service title missing")
			}
		}
	}
	if !found {
		t.Fatal("arrived order not searchable in arrival filter")
	}
	overview, err := svc.WorkerOverview(ctx, worker)
	must(err)
	if overview.Summary[1].Value < 1 {
		t.Fatal("arrived order missing from overview")
	}
	baseline := overview.Summary[1].Value
	_, err = db.Exec(`INSERT INTO work_order(org_id,work_order_no,order_id,assignee_id,status,priority) SELECT 1,$1 || n::text,$2,999997,'PENDING_ARRIVAL','NORMAL' FROM generate_series(1,105) n`, "UX-PAGE-"+stamp+"-", oid)
	must(err)
	overview, err = svc.WorkerOverview(ctx, worker)
	must(err)
	if overview.Summary[1].Value != baseline+105 {
		t.Fatal("overview counts were limited to first page")
	}
	paged, err := svc.WorkOrders(ctx, 1, "arrival", 999997, "检索测试街道", "", 2, 20)
	must(err)
	if paged.Total != 106 || len(paged.Items) != 20 {
		t.Fatalf("worker pagination failed: total=%d size=%d", paged.Total, len(paged.Items))
	}
	mustExec := func(query string, args ...any) { t.Helper(); _, err := db.Exec(query, args...); must(err) }
	mustExec(`UPDATE work_order SET status='IN_SERVICE',review_note='请补充处理结果照片' WHERE id=$1`, wid)
	view, err = svc.WorkerWorkOrder(ctx, worker, wid)
	must(err)
	if view.ReviewNote != "请补充处理结果照片" {
		t.Fatal("legacy review reason was hidden")
	}
	// Deletion is scoped, conditional, idempotent and keeps the source for auditing.
	extraID := parseID(view.Items[0].EvidencePairs[1].Before.ID)
	remove := ReplaceEvidenceRequest{PreviousMediaID: video, Version: view.Version}
	if err = svc.DeleteEvidence(ctx, auth.Principal{OrgID: 1, SubjectID: 999996, Role: "WORKER"}, wid, extraID, remove); err == nil {
		t.Fatal("other worker deleted evidence")
	}
	if err = svc.DeleteEvidence(ctx, worker, wid, extraID, ReplaceEvidenceRequest{PreviousMediaID: image, Version: view.Version}); err == nil {
		t.Fatal("stale photo deleted newer evidence")
	}
	if err = svc.DeleteEvidence(ctx, worker, wid, extraID, ReplaceEvidenceRequest{PreviousMediaID: video, Version: view.Version + 1}); err == nil {
		t.Fatal("stale work-order version accepted deletion")
	}
	must(svc.DeleteEvidence(ctx, worker, wid, extraID, remove))
	must(svc.DeleteEvidence(ctx, worker, wid, extraID, remove))
	must(db.QueryRow(`SELECT count(*) FROM work_order_event WHERE work_order_id=$1 AND event_code='EVIDENCE_REMOVED'`, wid).Scan(&events))
	if events != 1 {
		t.Fatal("deletion audit duplicated")
	}
	if err = mediaService.Delete(ctx, video, auth.Principal{OrgID: 1, Role: "ADMIN"}); err == nil {
		t.Fatal("removed original was deletable")
	}
	view, err = svc.WorkerWorkOrder(ctx, worker, wid)
	must(err)
	if len(view.Items[0].EvidencePairs) > 1 && view.Items[0].EvidencePairs[1].Before != nil {
		t.Fatal("deleted photo remains in gallery")
	}
	// The freed slot can receive a new photo.
	must(svc.BindEvidence(ctx, worker, wid, EvidenceRequest{Stage: "BEFORE", WorkOrderItemID: wiid, UnitNo: 2, MediaID: image, Version: view.Version}))
	mustExec(`UPDATE work_order SET status='WAITING_QA_AUDIT' WHERE id=$1`, wid)
	if err = svc.DeleteEvidence(ctx, worker, wid, eid, ReplaceEvidenceRequest{PreviousMediaID: replacement, Version: view.Version}); err == nil {
		t.Fatal("deleted submitted evidence")
	}

	if err = svc.ReplaceEvidence(ctx, worker, wid, eid, ReplaceEvidenceRequest{MediaID: image, PreviousMediaID: replacement, Version: view.Version}); err == nil {
		t.Fatal("reviewing evidence was editable")
	}
	view, err = svc.WorkerWorkOrder(ctx, worker, wid)
	must(err)
	if view.Items[0].EvidencePairs[0].Before.MediaID != fmt.Sprint(replacement) {
		t.Fatal("submitted gallery disappeared")
	}
	req.MediaID = image
	req.UnitNo = 3
	if err = svc.BindEvidence(ctx, worker, wid, req); err == nil {
		t.Fatal("bound evidence after submission")
	}
	// No unrelated records are removed by the fixture cleanup.
}
