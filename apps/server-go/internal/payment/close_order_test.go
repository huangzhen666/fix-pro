package payment

import (
	"context"
	"strings"
	"testing"

	"github.com/fixpro/server/internal/fulfillment"
	"github.com/fixpro/server/internal/platform/auth"
	"github.com/fixpro/server/internal/platform/config"
)

func TestCancelWithRefundStopsOnlyUnstartedWork(t *testing.T) {
	db := paymentDB(t)
	for _, state := range []string{"PENDING_ARRIVAL", "IN_SERVICE"} {
		t.Run(state, func(t *testing.T) {
			ctx := context.Background()
			customer, id := fixture(t, db)
			s := New(db, config.Payment{MockEnabled: true}, "local")
			if _, e := s.Prepare(ctx, customer, id, "MOCK"); e != nil {
				t.Fatal(e)
			}
			if e := s.Mock(ctx, customer, id, "SUCCESS"); e != nil {
				t.Fatal(e)
			}
			if _, e := db.Exec(`UPDATE customer_order SET status='FULFILLING' WHERE id=$1`, id); e != nil {
				t.Fatal(e)
			}
			var work int64
			if e := db.QueryRow(`INSERT INTO work_order(org_id,work_order_no,order_id,status,priority) VALUES(1,$1,$2,$3,'NORMAL') RETURNING id`, randomID("WO"), id, state).Scan(&work); e != nil {
				t.Fatal(e)
			}
			t.Cleanup(func() {
				db.Exec(`DELETE FROM work_order_status_history WHERE work_order_id=$1`, work)
				db.Exec(`DELETE FROM work_order WHERE id=$1`, work)
			})
			if _, e := db.Exec(`INSERT INTO order_support_request(org_id,order_id,kind,reason) VALUES(1,$1,'CANCEL','测试取消')`, id); e != nil {
				t.Fatal(e)
			}
			admin := auth.Principal{OrgID: 1, SubjectID: 1, AdminUserID: 1, Role: "ADMIN"}
			key := randomID("REFUND")
			_, err := s.refund(ctx, admin, id, 100, "调度取消测试", key, true)
			if state == "IN_SERVICE" {
				if err == nil || !strings.Contains(err.Error(), "ORDER_ALREADY_STARTED") {
					t.Fatalf("got %v", err)
				}
				overview, e := s.Overview(ctx, customer, id, false)
				if e != nil || overview.OrderStatus != "FULFILLING" || len(overview.Refunds) != 0 {
					t.Fatalf("%+v %v", overview, e)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if _, err = s.refund(ctx, admin, id, 100, "调度取消测试", key, true); err != nil {
				t.Fatal(err)
			}
			overview, e := s.Overview(ctx, customer, id, false)
			if e != nil || overview.Status != "REFUNDED" || overview.OrderStatus != "CANCELLED" || len(overview.Refunds) != 1 {
				t.Fatalf("%+v %v", overview, e)
			}
			var workStatus, supportStatus string
			if e = db.QueryRow(`SELECT w.status,s.status FROM work_order w JOIN order_support_request s ON s.order_id=w.order_id WHERE w.id=$1`, work).Scan(&workStatus, &supportStatus); e != nil || workStatus != "CANCELLED" || supportStatus != "APPROVED" {
				t.Fatalf("%s %s %v", workStatus, supportStatus, e)
			}
		})
	}
}

func TestConfirmOrderCanGroupTwoServicesIntoOneVisit(t *testing.T) {
	db := paymentDB(t)
	ctx := context.Background()
	customer, id := fixture(t, db)
	s := New(db, config.Payment{MockEnabled: true}, "local")
	if _, e := s.Prepare(ctx, customer, id, "MOCK"); e != nil {
		t.Fatal(e)
	}
	if e := s.Mock(ctx, customer, id, "SUCCESS"); e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		db.Exec(`DELETE FROM work_order_status_history WHERE work_order_id IN(SELECT id FROM work_order WHERE order_id=$1)`, id)
		db.Exec(`DELETE FROM work_order_item WHERE work_order_id IN(SELECT id FROM work_order WHERE order_id=$1)`, id)
		db.Exec(`DELETE FROM work_order WHERE order_id=$1`, id)
		db.Exec(`DELETE FROM order_item WHERE order_id=$1`, id)
	})
	if _, e := db.Exec(`INSERT INTO order_item(org_id,order_id,sku_id,sku_version,sku_code_snapshot,sku_name_snapshot,unit_snapshot,service_description_snapshot,demand_description,unit_price,quantity,subtotal_amount)
 SELECT 1,$1,1,1,'GROUP','测试项目'||n,'次','说明','',50,1,50 FROM generate_series(1,2) n`, id); e != nil {
		t.Fatal(e)
	}
	var version int
	if e := db.QueryRow(`SELECT version FROM customer_order WHERE id=$1`, id).Scan(&version); e != nil {
		t.Fatal(e)
	}
	admin := auth.Principal{OrgID: 1, SubjectID: 1, AdminUserID: 1, Role: "ADMIN"}
	ful := fulfillment.New(db, nil)
	key := randomID("MERGE")
	t.Cleanup(func() { db.Exec(`DELETE FROM idempotency_record WHERE org_id=1 AND idempotency_key=$1`, key) })
	result, e := ful.ConfirmOrder(ctx, admin, key, id, fulfillment.ConfirmRequest{Version: version, CombineItems: true})
	if e != nil || len(result.WorkOrders) != 1 {
		t.Fatalf("%+v %v", result, e)
	}
	detail, e := ful.CustomerOrder(ctx, customer, id)
	if e != nil || len(detail.WorkOrders) != 1 || detail.WorkOrders[0].ServiceTitle != "测试项目1、测试项目2" {
		t.Fatalf("%+v %v", detail, e)
	}
}
