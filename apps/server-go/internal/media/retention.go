package media

import (
	"context"
	"database/sql"
	"errors"

	"github.com/fixpro/server/internal/platform/logging"
)

// CollectEvidence retires unreferenced uploads after 7 days and evidence
// associated only with orders that have been closed for at least 90 days.
func (s *Service) CollectEvidence(ctx context.Context) error {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id,org_id FROM media_asset
		WHERE status='READY' AND purpose IN ('DEMAND_EVIDENCE','WORK_ORDER_EVIDENCE')
		  AND created_at < now()-interval '7 days' AND media_retention_due(org_id,id)
		ORDER BY created_at,id LIMIT 50`)
	if err != nil {
		return err
	}
	type candidate struct{ id, org int64 }
	var candidates []candidate
	for rows.Next() {
		var c candidate
		if err := rows.Scan(&c.id, &c.org); err != nil {
			rows.Close()
			return err
		}
		candidates = append(candidates, c)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	var failures []error
	for _, c := range candidates {
		if err := s.retireEvidence(ctx, c.org, c.id); err != nil {
			logging.Count(ctx, false)
			failures = append(failures, err)
		}
	}
	return errors.Join(append(failures, s.removeExpiredEvidence(ctx))...)
}

func (s *Service) retireEvidence(ctx context.Context, org, id int64) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Order mutations (including requests for after-sales support) take the
	// order lock first. Avoid waiting on orders or assets currently in use.
	var orders string
	err = tx.QueryRowContext(ctx, `
		SELECT COALESCE(array_agg(id)::text,'{}') FROM (
			SELECT o.id FROM customer_order o
			WHERE o.org_id=$1 AND o.id IN (SELECT order_id FROM media_retention_order_ids($1,$2))
			ORDER BY o.id FOR UPDATE OF o SKIP LOCKED
		) locked`, org, id).Scan(&orders)
	if err != nil {
		return err
	}
	var mediaID int64
	err = tx.QueryRowContext(ctx, `SELECT id FROM media_asset WHERE org_id=$1 AND id=$2 AND status='READY'
		FOR UPDATE SKIP LOCKED`, org, id).Scan(&mediaID)
	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return err
	}
	// Read again after locking: the initial scan can race with new bindings
	// or changes in order status. A new order reference defers this candidate.
	_, err = tx.ExecContext(ctx, `UPDATE media_asset SET status='VOID',retention_expired_at=now()
		WHERE org_id=$1 AND id=$2 AND media_retention_due($1,$2)
		AND NOT EXISTS (SELECT 1 FROM media_retention_order_ids($1,$2) r WHERE NOT (r.order_id=ANY($3::bigint[])))`, org, mediaID, orders)
	if err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Service) removeExpiredEvidence(ctx context.Context) error {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id,object_key FROM media_asset
		WHERE status='VOID' AND retention_expired_at IS NOT NULL AND object_deleted_at IS NULL
		  AND media_retention_due(org_id,id)
		ORDER BY id LIMIT 100`)
	if err != nil {
		return err
	}
	type expired struct {
		id  int64
		key string
	}
	var batch []expired
	for rows.Next() {
		var item expired
		if err := rows.Scan(&item.id, &item.key); err != nil {
			rows.Close()
			return err
		}
		batch = append(batch, item)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	var failures []error
	for _, item := range batch {
		err := s.removeVoidedObject(ctx, item.id, item.key)
		logging.Count(ctx, err == nil)
		if err != nil {
			failures = append(failures, err)
		}
	}
	return errors.Join(failures...)
}
