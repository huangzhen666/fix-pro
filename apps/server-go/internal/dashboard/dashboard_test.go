package dashboard

import (
	"context"
	"database/sql"
	"fmt"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func TestOverviewBusinessDatesMoneyAndTenantIsolation(t *testing.T) {
	dsn := os.Getenv("DASHBOARD_TEST_DSN")
	if dsn == "" {
		t.Skip("disposable DASHBOARD_TEST_DSN required")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var name string
	if err = db.QueryRow(`SELECT current_database()`).Scan(&name); err != nil || !strings.HasSuffix(name, "_test") {
		t.Fatal("disposable _test database required", err)
	}
	org := time.Now().UnixNano() / 1000
	foreign := org + 1
	defer func() {
		for _, table := range []string{"payment_refund", "payment_order", "work_order", "customer_order", "customer"} {
			if _, e := db.Exec("DELETE FROM "+table+" WHERE org_id IN ($1,$2)", org, foreign); e != nil {
				t.Error(e)
			}
		}
	}()
	now, _ := time.Parse(time.RFC3339, "2026-11-20T00:30:00+08:00")
	midnight := now.Add(-30 * time.Minute)
	old := midnight.AddDate(0, 0, -8)
	exec := func(query string, args ...any) {
		t.Helper()
		if _, e := db.Exec(query, args...); e != nil {
			t.Fatal(e)
		}
	}
	var customer int64
	if e := db.QueryRow(`INSERT INTO customer(org_id,display_name,source_channel,mobile_cipher,mobile_hash,created_at) VALUES($1,'测试客户','WECHAT_MINI',decode('01','hex'),decode(md5(($1::bigint)::text)||md5(($1::bigint)::text),'hex'),$2) RETURNING id`, org, midnight).Scan(&customer); e != nil {
		t.Fatal(e)
	}
	exec(`INSERT INTO customer(org_id,display_name,source_channel,created_at,mobile_cipher,mobile_hash) VALUES($1,'非微信客户','TEST',$3,decode('01','hex'),decode(md5('test')||md5('test'),'hex')),($2,'其他组织','WECHAT_MINI',$3,decode('01','hex'),decode(md5('other')||md5('other'),'hex')),($1,'未来客户','WECHAT_MINI',$4,decode('01','hex'),decode(md5('future')||md5('future'),'hex'))`, org, foreign, midnight, now.Add(time.Hour))
	seq := 0
	order := func(tenant int64, amount int64, at time.Time, status string) int64 {
		t.Helper()
		seq++
		var id int64
		e := db.QueryRow(`INSERT INTO customer_order(org_id,order_no,customer_id,contact_name,contact_mobile,service_address,order_type,status,total_amount,created_at) VALUES($1,$2,$3,'测试客户','13800138000','测试地址','SERVICE',$4,$5,$6) RETURNING id`, tenant, fmt.Sprintf("D%d-%d", org, seq), customer, status, amount, at).Scan(&id)
		if e != nil {
			t.Fatal(e)
		}
		return id
	}
	pendingOrder := order(org, 10000, midnight, "PENDING_CONFIRMATION")
	order(org, 3000, now, "CANCELLED")
	order(org, 999999, now.Add(time.Hour), "PENDING_CONFIRMATION")
	order(foreign, 999999, midnight, "PENDING_CONFIRMATION")
	payment := func(tenant int64, amount int64, channel, status string, paid time.Time) int64 {
		t.Helper()
		oid := order(tenant, amount, old, "COMPLETED")
		var id int64
		e := db.QueryRow(`INSERT INTO payment_order(org_id,order_id,customer_id,channel,out_trade_no,amount,status,expires_at,paid_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING id`, tenant, oid, customer, channel, fmt.Sprintf("P%d-%d", org, seq), amount, status, now.Add(time.Hour), paid).Scan(&id)
		if e != nil {
			t.Fatal(e)
		}
		return id
	}
	payment(org, 13000, "WECHAT", "SUCCESS", midnight)
	oldPay := payment(org, 20000, "WECHAT", "SUCCESS", old)
	mock := payment(org, 99999, "MOCK", "SUCCESS", midnight)
	payment(org, 88888, "WECHAT", "PENDING", midnight)
	payment(org, 5000, "WECHAT", "SUCCESS", midnight.Add(-time.Second))
	payment(org, 99999, "WECHAT", "SUCCESS", now.Add(time.Hour))
	otherPay := payment(foreign, 999999, "WECHAT", "SUCCESS", midnight)
	refund := func(tenant, pay, amount int64, status, key string) {
		t.Helper()
		exec(`INSERT INTO payment_refund(org_id,payment_id,out_refund_no,amount,reason,status,operator_id,idempotency_key,created_at,completed_at) VALUES($1,$2,$3,$4,'测试',$5,1,$3,$6,$7)`, tenant, pay, fmt.Sprintf("R%d-%s", org, key), amount, status, old, midnight)
	}
	refund(org, oldPay, 15000, "SUCCESS", "real")
	refund(org, oldPay, 1000, "PROCESSING", "pending")
	refund(org, mock, 9999, "SUCCESS", "mock")
	refund(foreign, otherPay, 999999, "SUCCESS", "foreign")
	for i, status := range []string{"PENDING_DISPATCH", "PENDING_ACCEPT", "IN_SERVICE", "WAITING_QA_AUDIT", "WAITING_DIRECTOR_AUDIT", "WAITING_CUSTOMER_SERVICE_CONFIRMATION", "SECOND_VISIT_PENDING", "REWORK_REQUIRED", "WAITING_COMPLETION_REVIEW", "FINISHED"} {
		exec(`INSERT INTO work_order(org_id,work_order_no,order_id,status,priority,created_at) VALUES($1,$2,$3,$4,'NORMAL',$5)`, org, fmt.Sprintf("W%d-%d", org, i), pendingOrder, status, old)
	}
	exec(`INSERT INTO work_order(org_id,work_order_no,order_id,status,priority,created_at) VALUES($1,$2,$3,'PENDING_DISPATCH','NORMAL',$4)`, foreign, fmt.Sprintf("W%d-foreign", org), pendingOrder, old)
	got, e := New(db).Overview(context.Background(), org, now)
	if e != nil {
		t.Fatal(e)
	}
	if got.Today != (Day{Date: "2026-11-20", Orders: 2, OrderAmount: 13000, PaidAmount: 13000, RefundAmount: 15000, NewCustomers: 1}) {
		t.Fatalf("today=%+v", got.Today)
	}
	if len(got.Trend) != 7 || got.Trend[0].Date != "2026-11-14" || got.Trend[5].PaidAmount != 5000 {
		t.Fatalf("trend=%+v", got.Trend)
	}
	if got.Timezone != "Asia/Shanghai" || !got.AsOf.Equal(now) {
		t.Fatalf("time metadata=%+v", got)
	}
	if got.Pending["ORDER_PENDING_CONFIRMATION"] != 1 || got.Pending["PENDING_DISPATCH"] != 1 || got.Pending["SECOND_VISIT_PENDING"] != 1 || got.Pending["WAITING_QA_AUDIT"] != 1 || got.Pending["FINISHED"] != 0 {
		t.Fatalf("pending=%+v", got.Pending)
	}
	empty, e := New(db).Overview(context.Background(), org+2, now)
	if e != nil {
		t.Fatal(e)
	}
	if len(empty.Trend) != 7 || empty.Today.Orders != 0 || empty.Today.PaidAmount != 0 || empty.Today.RefundAmount != 0 || empty.Today.NewCustomers != 0 {
		t.Fatalf("empty=%+v", empty)
	}
}

func TestDashboardRejectsAnonymous(t *testing.T) {
	w := httptest.NewRecorder()
	New(nil).ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/admin/dashboard", nil))
	if w.Code != 401 {
		t.Fatalf("status=%d", w.Code)
	}
}
