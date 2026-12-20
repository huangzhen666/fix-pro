package main

import (
	"context"
	"database/sql"
	"fmt"
)

// Leave pricing, notices, booking limits and publication to the operator.
func seedCleaning(ctx context.Context, tx *sql.Tx, orgID int64) error {
	seedKey := fmt.Sprintf("LAUNCH-HANCHUAN-CLEANING-%d", orgID)
	var exists bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM service_sku WHERE org_id=$1 AND (seed_key=$2 OR name='全屋保洁'))`,
		orgID, seedKey).Scan(&exists); err != nil || exists {
		return err
	}
	var category int64
	err := tx.QueryRowContext(ctx, `SELECT id FROM service_category
		WHERE org_id=$1 AND name='家庭保洁' AND parent_id IS NULL ORDER BY id LIMIT 1`, orgID).Scan(&category)
	if err == sql.ErrNoRows {
		err = tx.QueryRowContext(ctx, `INSERT INTO service_category(org_id,name,sort_order,status)
			VALUES($1,'家庭保洁',10,'ACTIVE') RETURNING id`, orgID).Scan(&category)
	}
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO service_sku
		(org_id,category_id,sku_code,name,service_description,service_notice,price_mode,base_price,unit,status,created_by,updated_by,seed_key)
		VALUES ($1,$2,'SVC-CLEANING',$3,'','','FIXED',0,'次','DRAFT','launch','launch',$4)`,
		orgID, category, "全屋保洁", seedKey); err != nil {
		return err
	}
	fmt.Println("已准备全屋保洁草稿")
	return nil
}
