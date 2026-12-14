package app

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/fixpro/server/internal/dashboard"
	"github.com/fixpro/server/internal/platform/auth"
	"github.com/fixpro/server/internal/platform/config"
	"go.uber.org/zap"
)

func TestDashboardSessionPermissionAndOrganization(t *testing.T) {
	dsn := os.Getenv("DASHBOARD_TEST_DSN")
	if dsn == "" {
		t.Skip("disposable DASHBOARD_TEST_DSN required")
	}
	db, e := sql.Open("pgx", dsn)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	var name string
	if e = db.QueryRow(`SELECT current_database()`).Scan(&name); e != nil || !strings.HasSuffix(name, "_test") {
		t.Fatal("disposable _test database required", e)
	}
	org := time.Now().UnixNano() / 1000
	defer func() {
		for _, table := range []string{"admin_user", "admin_role", "customer_order"} {
			if _, err := db.Exec("DELETE FROM "+table+" WHERE org_id=$1", org); err != nil {
				t.Error(err)
			}
		}
	}()
	hash, e := auth.HashPassword("dashboard-test-only-password")
	if e != nil {
		t.Fatal(e)
	}
	var role int64
	if e = db.QueryRow(`INSERT INTO admin_role(org_id,role_code,name) VALUES($1,'dashboard-test','概览测试') RETURNING id`, org).Scan(&role); e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec(`INSERT INTO admin_role_permission(org_id,role_id,permission_id) SELECT $1,$2,id FROM admin_permission WHERE permission_code='dashboard.view'`, org, role); e != nil {
		t.Fatal(e)
	}
	if _, e = db.Exec(`INSERT INTO customer_order(org_id,order_no,customer_id,contact_name,contact_mobile,service_address,order_type,status) VALUES($1,$2,0,'测试','13800138000','测试地址','SERVICE','PENDING_CONFIRMATION')`, org, fmt.Sprintf("DASH%d", org)); e != nil {
		t.Fatal(e)
	}
	ctx, cancel := context.WithCancel(context.Background())
	handler, e := NewWithContext(ctx, config.Config{Env: "local", MediaDriver: "local", MediaLocalRoot: t.TempDir()}, db, zap.NewNop())
	if e != nil {
		cancel()
		t.Fatal(e)
	}
	defer func() {
		cancel()
		wait, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		if err := handler.(*runningApplication).Wait(wait); err != nil {
			t.Error(err)
		}
	}()
	sessions := auth.NewSessionStore(db, false)
	for _, allowed := range []bool{true, false} {
		username := fmt.Sprintf("dashboard-%t", allowed)
		var id int64
		if e = db.QueryRow(`INSERT INTO admin_user(org_id,username,display_name,password_hash,must_change_password) VALUES($1,$2,'测试管理员',$3,false) RETURNING id`, org, username, hash).Scan(&id); e != nil {
			t.Fatal(e)
		}
		if allowed {
			if _, e = db.Exec(`INSERT INTO admin_user_role(org_id,user_id,role_id) VALUES($1,$2,$3)`, org, id, role); e != nil {
				t.Fatal(e)
			}
		}
		login, err := sessions.Login(context.Background(), org, username, "dashboard-test-only-password", "test", "")
		if err != nil {
			t.Fatal(err)
		}
		cookies := httptest.NewRecorder()
		sessions.SetCookies(cookies, login)
		r := httptest.NewRequest("GET", "/api/v1/admin/dashboard?orgId=1", nil)
		for _, cookie := range cookies.Result().Cookies() {
			r.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if !allowed {
			if w.Code != 403 {
				t.Fatalf("missing permission status=%d body=%s", w.Code, w.Body.String())
			}
			continue
		}
		if w.Code != 200 || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("dashboard status=%d body=%s", w.Code, w.Body.String())
		}
		var response struct {
			Data dashboard.Overview `json:"data"`
		}
		if err = json.Unmarshal(w.Body.Bytes(), &response); err != nil {
			t.Fatal(err)
		}
		if response.Data.Today.Orders != 1 || response.Data.Pending["ORDER_PENDING_CONFIRMATION"] != 1 {
			t.Fatalf("session organization ignored: %+v", response.Data)
		}
	}
}
