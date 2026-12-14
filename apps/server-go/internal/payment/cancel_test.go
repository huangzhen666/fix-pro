package payment

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/fixpro/server/internal/fulfillment"
	"github.com/fixpro/server/internal/platform/config"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestCustomerCancelOwnershipIdempotencyAndCounts(t *testing.T) {
	db := paymentDB(t)
	ctx := context.Background()
	p, id := fixture(t, db)
	s := New(db, config.Payment{MockEnabled: true}, "local")
	counts, e := s.Counts(ctx, p)
	if e != nil || counts.PendingPayment != 1 {
		t.Fatalf("counts %+v %v", counts, e)
	}
	other := p
	other.SubjectID++
	if e = s.Cancel(ctx, other, id); e == nil {
		t.Fatal("other customer cancelled order")
	}
	other = p
	other.OrgID++
	if e = s.Cancel(ctx, other, id); e == nil {
		t.Fatal("other tenant cancelled order")
	}
	pay, e := s.Prepare(ctx, p, id, "MOCK")
	if e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 2; i++ {
		if e = s.Cancel(ctx, p, id); e != nil {
			t.Fatal(e)
		}
	}
	out, e := s.Overview(ctx, p, id, false)
	if e != nil || out.OrderStatus != "CANCELLED" || out.Status != "CLOSED" || out.CanCancel || out.Payments[0].Status != "CLOSED" {
		t.Fatalf("cancel %+v %v", out, e)
	}
	if e = s.Mock(ctx, p, id, "SUCCESS"); e == nil {
		t.Fatal("cancelled mock paid")
	}
	var histories int
	if e = db.QueryRow(`SELECT count(*) FROM order_status_history WHERE order_id=$1 AND event_code='CUSTOMER_CANCELLED'`, id).Scan(&histories); e != nil || histories != 1 {
		t.Fatalf("history %d %v", histories, e)
	}
	counts, e = s.Counts(ctx, p)
	if e != nil || counts.PendingPayment != 0 || counts.Returned != 0 {
		t.Fatalf("cancel counts %+v %v", counts, e)
	}
	var status string
	if e = db.QueryRow(`SELECT status FROM payment_order WHERE id=$1::bigint`, pay.Payment.ID).Scan(&status); e != nil || status != "CLOSED" {
		t.Fatal(status, e)
	}
	p2, id2 := fixture(t, db)
	if _, e = s.Prepare(ctx, p2, id2, "MOCK"); e != nil {
		t.Fatal(e)
	}
	if e = s.Mock(ctx, p2, id2, "SUCCESS"); e != nil {
		t.Fatal(e)
	}
	if e = s.Cancel(ctx, p2, id2); e == nil {
		t.Fatal("paid order cancelled")
	}
	p3, id3 := fixture(t, db)
	db.Exec(`UPDATE customer_order SET status='FULFILLING' WHERE id=$1`, id3)
	if e = s.Cancel(ctx, p3, id3); e == nil {
		t.Fatal("fulfilling order cancelled")
	}
}
func TestExpiryCancelsOrdersWithAndWithoutPendingPayment(t *testing.T) {
	db := paymentDB(t)
	ctx := context.Background()
	s := New(db, config.Payment{MockEnabled: true, WechatEnabled: true}, "local")
	for _, channel := range []string{"", "MOCK", "WECHAT"} {
		p, id := fixture(t, db)
		if channel != "" {
			if _, e := s.Prepare(ctx, p, id, channel); e != nil {
				t.Fatal(e)
			}
		}
		if e := s.ExpireDue(ctx, p); e != nil {
			t.Fatal(e)
		}
		var state string
		db.QueryRow(`SELECT status FROM customer_order WHERE id=$1`, id).Scan(&state)
		if state != "PENDING_CONFIRMATION" {
			t.Fatal("early expiry")
		}
		db.Exec(`UPDATE customer_order SET payment_expires_at=now()-interval '1 second' WHERE id=$1`, id)
		for i := 0; i < 2; i++ {
			if e := s.ExpireDue(ctx, p); e != nil {
				t.Fatal(e)
			}
		}
		out, e := s.Overview(ctx, p, id, false)
		if e != nil || out.OrderStatus != "CANCELLED" || out.CanCancel {
			t.Fatalf("%s expiry %+v %v", channel, out, e)
		}
		counts, e := s.Counts(ctx, p)
		if e != nil || counts.PendingPayment != 0 {
			t.Fatal(counts, e)
		}
		var n int
		db.QueryRow(`SELECT count(*) FROM order_status_history WHERE order_id=$1 AND event_code='PAYMENT_EXPIRED'`, id).Scan(&n)
		if n != 1 {
			t.Fatal("duplicate expiry history")
		}
	}
}
func TestCountsAreNotLimitedToFirstPage(t *testing.T) {
	db := paymentDB(t)
	ctx := context.Background()
	p, id := fixture(t, db)
	s := New(db, config.Payment{}, "local")
	_, e := db.Exec(`INSERT INTO customer_order(org_id,order_no,customer_id,contact_name,contact_mobile,service_address,order_type,status,total_amount,payment_expires_at) SELECT org_id,left(order_no,27)||'-'||g,customer_id,contact_name,contact_mobile,service_address,order_type,status,total_amount,payment_expires_at FROM customer_order CROSS JOIN generate_series(1,50) g WHERE id=$1`, id)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { db.Exec(`DELETE FROM customer_order WHERE customer_id=$1 AND id<>$2`, p.SubjectID, id) })
	page, e := fulfillment.New(db, nil).CustomerOrders(ctx, p, "PENDING_PAYMENT", 1, 50)
	if e != nil || len(page.Items) != 50 || page.Total != 51 {
		t.Fatalf("page %+v %v", page, e)
	}
	counts, e := s.Counts(ctx, p)
	if e != nil || counts.PendingPayment != 51 {
		t.Fatalf("aggregate %+v %v", counts, e)
	}
	if e = s.Cancel(ctx, p, id); e != nil {
		t.Fatal(e)
	}
	counts, e = s.Counts(ctx, p)
	if e != nil || counts.PendingPayment != 50 {
		t.Fatal(counts, e)
	}
}
func TestCancelledRealPaymentIsClosedBeforeOriginalDeadline(t *testing.T) {
	db := paymentDB(t)
	ctx := context.Background()
	p, id := fixture(t, db)
	secret := strings.Repeat("b", 32)
	cfg := config.Payment{WechatEnabled: true, AppID: "app", MerchantID: "merchant", BridgeSecret: secret, TicketSecret: strings.Repeat("t", 32)}
	s := New(db, cfg, "staging")
	pay, e := s.Prepare(ctx, p, id, "WECHAT")
	if e != nil {
		t.Fatal(e)
	}
	if e = s.Cancel(ctx, p, id); e != nil {
		t.Fatal(e)
	}
	if e = s.SavePrepay(ctx, pay.Ticket, "wx-racing-prepay"); e == nil {
		t.Fatal("cancelled order returned a newly created prepay")
	}
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		var body struct {
			Expired bool   `json:"expired"`
			Trade   string `json:"out_trade_no"`
		}
		if e := json.NewDecoder(r.Body).Decode(&body); e != nil {
			t.Error(e)
		}
		if !body.Expired || body.Trade != pay.Payment.OutTradeNo {
			t.Error("cancelled transaction not requested for close")
		}
		ev := Event{Kind: "PAYMENT", Channel: "WECHAT", OutTradeNo: pay.Payment.OutTradeNo, TransactionID: "CLOSED_" + pay.Payment.OutTradeNo, Amount: 100, Total: 100, Currency: "CNY", AppID: "app", MerchantID: "merchant", Status: "CLOSED"}
		raw, _ := json.Marshal(ev)
		stamp := strconv.FormatInt(time.Now().Unix(), 10)
		w.Header().Set("X-Pay-Timestamp", stamp)
		w.Header().Set("X-Pay-Signature", signature(secret, "RESPONSE", r.URL.Path, stamp, r.Header.Get("X-Pay-Nonce"), raw))
		w.Write(raw)
	}))
	defer server.Close()
	s.bridge.cfg.BridgeURL = server.URL
	if e = s.Reconcile(ctx); e != nil {
		t.Fatal(e)
	}
	if calls != 1 {
		t.Fatalf("close requests %d", calls)
	}
}
func TestCustomerCancellationRacesRealReceipt(t *testing.T) {
	db := paymentDB(t)
	ctx := context.Background()
	p, id := fixture(t, db)
	s := New(db, config.Payment{WechatEnabled: true, AppID: "app", MerchantID: "merchant", TicketSecret: strings.Repeat("t", 32)}, "staging")
	pay, e := s.Prepare(ctx, p, id, "WECHAT")
	if e != nil {
		t.Fatal(e)
	}
	var wg sync.WaitGroup
	wg.Add(2)
	var receiptError error
	go func() { defer wg.Done(); _ = s.Cancel(ctx, p, id) }()
	go func() {
		defer wg.Done()
		receiptError = s.Apply(ctx, Event{Kind: "PAYMENT", Channel: "WECHAT", OutTradeNo: pay.Payment.OutTradeNo, TransactionID: fmt.Sprintf("WX-%d", id), Amount: 100, Total: 100, Currency: "CNY", AppID: "app", MerchantID: "merchant", Status: "SUCCESS"})
	}()
	wg.Wait()
	if receiptError != nil {
		t.Fatal(receiptError)
	}
	out, e := s.Overview(ctx, p, id, false)
	if e != nil || out.Paid != 100 || out.Payments[0].Status != "SUCCESS" {
		t.Fatal(out, e)
	}
}

func TestRatedOrdersLeavePendingRating(t *testing.T) {
	db := paymentDB(t)
	ctx := context.Background()
	p, id := fixture(t, db)
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	_, err := db.Exec(`UPDATE customer_order SET status='COMPLETED' WHERE id=$1`, id)
	must(err)
	var workIDs []int64
	t.Cleanup(func() {
		for _, wid := range workIDs {
			db.Exec(`DELETE FROM customer_rating WHERE work_order_id=$1`, wid)
			db.Exec(`DELETE FROM completion_submission WHERE work_order_id=$1`, wid)
			db.Exec(`DELETE FROM work_order WHERE id=$1`, wid)
		}
	})
	for i := 0; i < 2; i++ {
		var wid int64
		must(db.QueryRow(`INSERT INTO work_order(org_id,work_order_no,order_id,status,priority,customer_acceptance_status) VALUES($1,$2,$3,'FINISHED','NORMAL','MANUAL_ACCEPTED') RETURNING id`, p.OrgID, fmt.Sprintf("RATING-%d-%d", id, i), id).Scan(&wid))
		workIDs = append(workIDs, wid)
		_, err = db.Exec(`INSERT INTO completion_submission(org_id,work_order_id,attempt_no,worker_id,summary) VALUES($1,$2,1,0,'test completion')`, p.OrgID, wid)
		must(err)
	}
	payments := New(db, config.Payment{}, "local")
	fulfill := fulfillment.New(db, nil)
	check := func(want int64) {
		t.Helper()
		counts, e := payments.Counts(ctx, p)
		must(e)
		page, e := fulfill.CustomerOrders(ctx, p, "PENDING_RATING", 1, 20)
		must(e)
		if counts.PendingRating != want || page.Total != want || int64(len(page.Items)) != want {
			t.Fatalf("rating count/list mismatch: %+v %+v", counts, page)
		}
	}
	check(1)
	must(fulfill.SubmitRating(ctx, p, workIDs[0], fulfillment.RatingRequest{Stars: 5, Content: "test"}))
	check(1) // Another work order in the same order still needs a rating.
	must(fulfill.SubmitRating(ctx, p, workIDs[1], fulfillment.RatingRequest{Stars: 5, Content: "test"}))
	check(0)
	detail, e := fulfill.CustomerOrder(ctx, p, id)
	must(e)
	for _, work := range detail.WorkOrders {
		if !work.Rated {
			t.Fatal("rated work order still presents a rating action")
		}
	}
	all, e := fulfill.CustomerOrders(ctx, p, "", 1, 20)
	must(e)
	if all.Total != 1 {
		t.Fatal("rated order disappeared from all orders")
	}
}

func TestPendingAcceptanceCountMatchesCustomerFilter(t *testing.T) {
	db := paymentDB(t)
	ctx := context.Background()
	p, id := fixture(t, db)
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	var workIDs []int64
	t.Cleanup(func() {
		for _, wid := range workIDs {
			db.Exec(`DELETE FROM work_order WHERE id=$1`, wid)
		}
	})
	_, err := db.Exec(`UPDATE customer_order SET status='FULFILLING' WHERE id=$1`, id)
	must(err)
	for i, status := range []string{"WAITING_QA_AUDIT", "WAITING_ACCEPTANCE"} {
		var wid int64
		must(db.QueryRow(`INSERT INTO work_order(org_id,work_order_no,order_id,status,priority,customer_acceptance_status) VALUES($1,$2,$3,$4,'NORMAL','PENDING') RETURNING id`, p.OrgID, fmt.Sprintf("ACCEPT-%d-%d", id, i), id, status).Scan(&wid))
		workIDs = append(workIDs, wid)
	}
	service := New(db, config.Payment{}, "local")
	fulfill := fulfillment.New(db, nil)
	check := func(want int64) {
		t.Helper()
		counts, err := service.Counts(ctx, p)
		must(err)
		page, err := fulfill.CustomerOrders(ctx, p, "PENDING_ACCEPTANCE", 1, 20)
		must(err)
		if counts.PendingAcceptance != want || page.Total != want || int64(len(page.Items)) != want {
			t.Fatalf("acceptance count/filter mismatch %+v %+v", counts, page)
		}
	}
	check(1)
	_, err = db.Exec(`UPDATE work_order SET customer_acceptance_status='MANUAL_ACCEPTED' WHERE id=$1`, workIDs[0])
	must(err)
	check(1)
	_, err = db.Exec(`UPDATE work_order SET status='REWORK_REQUIRED',customer_acceptance_status='REJECTED' WHERE id=$1`, workIDs[1])
	must(err)
	check(0)
}
