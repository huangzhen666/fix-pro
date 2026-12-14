package app

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"fmt"
	"github.com/fixpro/server/internal/platform/config"
	"go.uber.org/zap"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestCustomerOrderCancellationAndCountsHTTP(t *testing.T) {
	dsn := os.Getenv("ORDER_LIFECYCLE_TEST_DSN")
	if dsn == "" {
		t.Skip("disposable ORDER_LIFECYCLE_TEST_DSN required")
	}
	db, e := sql.Open("pgx", dsn)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	var database string
	if e = db.QueryRow(`SELECT current_database()`).Scan(&database); e != nil || !strings.HasSuffix(database, "_test") {
		t.Fatal("disposable database required", e)
	}
	stamp := fmt.Sprintf("LC%d", time.Now().UnixNano())
	var customer int64
	if e = db.QueryRow(`INSERT INTO customer(org_id,display_name,mobile_cipher,mobile_hash) VALUES(1,$1::text,decode('01','hex'),decode(md5($1::text)||md5($1::text),'hex')) RETURNING id`, stamp).Scan(&customer); e != nil {
		t.Fatal(e)
	}
	defer func() {
		db.Exec(`DELETE FROM customer_session WHERE customer_id=$1`, customer)
		db.Exec(`DELETE FROM audit_log WHERE resource_type='ORDER' AND resource_id IN(SELECT id::text FROM customer_order WHERE customer_id=$1)`, customer)
		db.Exec(`DELETE FROM order_status_history WHERE order_id IN(SELECT id FROM customer_order WHERE customer_id=$1)`, customer)
		db.Exec(`DELETE FROM customer_order WHERE customer_id=$1`, customer)
		db.Exec(`DELETE FROM customer WHERE id=$1`, customer)
	}()
	var current, expired int64
	for _, tc := range []struct {
		id     *int64
		ttl    time.Duration
		suffix string
	}{{&current, 15 * time.Minute, "A"}, {&expired, -time.Minute, "B"}} {
		if e = db.QueryRow(`INSERT INTO customer_order(org_id,order_no,customer_id,contact_name,contact_mobile,service_address,order_type,status,total_amount,payment_expires_at) VALUES(1,$1,$2,'测试','13800138000','测试地址','SERVICE','PENDING_CONFIRMATION',100,$3) RETURNING id`, stamp+tc.suffix, customer, time.Now().Add(tc.ttl)).Scan(tc.id); e != nil {
			t.Fatal(e)
		}
	}
	token := strings.Repeat("x", 32) + stamp
	hash := sha256.Sum256([]byte(token))
	if _, e = db.Exec(`INSERT INTO customer_session(org_id,customer_id,appid,openid,token_hash,expires_at) VALUES(1,$1,'app','test-openid',$2,now()+interval '1 hour')`, customer, hash[:]); e != nil {
		t.Fatal(e)
	}
	ctx, cancel := context.WithCancel(context.Background())
	h, e := NewWithContext(ctx, config.Config{Env: "local", HTTPAddr: "127.0.0.1:8080", MediaDriver: "local", MediaLocalRoot: t.TempDir(), WechatAppID: "app", CustomerOrgID: 1, Payment: config.Payment{MockEnabled: true, OrderTTL: 15 * time.Minute}}, db, zap.NewNop())
	if e != nil {
		cancel()
		t.Fatal(e)
	}
	defer func() {
		cancel()
		wait, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		if app, ok := h.(interface{ Wait(context.Context) error }); ok {
			if e = app.Wait(wait); e != nil {
				t.Error(e)
			}
		}
	}()
	call := func(method, path string) map[string]any {
		t.Helper()
		r := httptest.NewRequest(method, path, nil)
		r.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 200 {
			t.Fatalf("%s: %d %s", path, w.Code, w.Body.String())
		}
		var data struct {
			Data map[string]any `json:"data"`
		}
		if e = json.Unmarshal(w.Body.Bytes(), &data); e != nil {
			t.Fatal(e)
		}
		return data.Data
	}
	for i := 0; i < 2; i++ {
		if n := call("GET", "/api/v1/mini/orders/counts")["pendingPayment"]; n != float64(1) {
			t.Fatal("count changed after read", n)
		}
	}
	// Insert after the startup job: an order read must expire it without waiting another minute.
	if _, e = db.Exec(`INSERT INTO customer_order(org_id,order_no,customer_id,contact_name,contact_mobile,service_address,order_type,status,total_amount,payment_expires_at) VALUES(1,$1,$2,'测试','13800138000','测试地址','SERVICE','PENDING_CONFIRMATION',100,now()-interval '1 second')`, stamp+"C", customer); e != nil {
		t.Fatal(e)
	}
	if n := call("GET", "/api/v1/mini/orders/counts")["pendingPayment"]; n != float64(1) {
		t.Fatal("read did not expire new overdue order", n)
	}
	for i := 0; i < 2; i++ {
		if v := call("POST", fmt.Sprintf("/api/v1/mini/orders/%d/cancel", current))["cancelled"]; v != true {
			t.Fatal(v)
		}
	}
	if n := call("GET", "/api/v1/mini/orders/counts")["pendingPayment"]; n != float64(0) {
		t.Fatal("cancel not reflected", n)
	}
	var status string
	if e = db.QueryRow(`SELECT status FROM customer_order WHERE id=$1`, expired).Scan(&status); e != nil || status != "CANCELLED" {
		t.Fatal("expired order remains payable", status, e)
	}
}
