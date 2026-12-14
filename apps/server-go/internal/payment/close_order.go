package payment

import (
	"context"
	"database/sql"

	"github.com/fixpro/server/internal/platform/auth"
	"github.com/fixpro/server/internal/platform/httpx"
)

// Lock work orders before the business order, following fulfillment's lock
// order. Checking the count after locking the order detects a concurrent confirm.
func lockCancellableWork(ctx context.Context, tx *sql.Tx, org, id int64) (int, error) {
	rows, err := tx.QueryContext(ctx, `SELECT status,visit_round FROM work_order WHERE org_id=$1 AND order_id=$2 ORDER BY id FOR UPDATE`, org, id)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	count := 0
	for rows.Next() {
		var status string
		var round int
		if err = rows.Scan(&status, &round); err != nil {
			return 0, err
		}
		if round != 1 || (status != "PENDING_DISPATCH" && status != "PENDING_ACCEPT" && status != "PENDING_ARRIVAL" && status != "ARRIVED" && status != "CANCELLED") {
			return 0, httpx.E("ORDER_ALREADY_STARTED", "已有服务开始，请按实际完成情况处理售后", 409)
		}
		count++
	}
	return count, rows.Err()
}

func closeRefundedOrder(ctx context.Context, tx *sql.Tx, p auth.Principal, id int64, previous, note string) error {
	if _, err := tx.ExecContext(ctx, `INSERT INTO work_order_status_history(org_id,work_order_id,from_status,to_status,event_code,operator_type,operator_id,operator_name,reason)
 SELECT org_id,id,status,'CANCELLED','ORDER_SERVICE_CANCELLED','ADMIN',$3,$4,$5 FROM work_order WHERE org_id=$1 AND order_id=$2 AND status<>'CANCELLED'`, p.OrgID, id, p.SubjectID, p.Name, note); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE work_order SET status='CANCELLED',auto_accept_due_at=NULL,closed_at=now(),version=version+1 WHERE org_id=$1 AND order_id=$2 AND status<>'CANCELLED'`, p.OrgID, id); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE customer_order SET status='CANCELLED',cancel_reason=$3,cancelled_at=now(),version=version+1 WHERE org_id=$1 AND id=$2`, p.OrgID, id, note); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE order_support_request SET status='APPROVED',response=$3,operator_id=$4,handled_at=now()
 WHERE org_id=$1 AND order_id=$2 AND kind='CANCEL' AND status='PENDING'`, p.OrgID, id, note, p.SubjectID); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `INSERT INTO order_status_history(org_id,order_id,from_status,to_status,event_code,operator_type,operator_id,operator_name,reason)
 VALUES($1,$2,$3,'CANCELLED','ADMIN_CANCEL_AND_REFUND','ADMIN',$4,$5,$6)`, p.OrgID, id, previous, p.SubjectID, p.Name, note)
	return err
}
