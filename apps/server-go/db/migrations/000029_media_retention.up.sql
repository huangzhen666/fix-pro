ALTER TABLE customer_order ADD COLUMN media_retention_hold_reason TEXT;
ALTER TABLE media_asset ADD COLUMN retention_expired_at TIMESTAMPTZ;

CREATE INDEX idx_media_retention_candidates ON media_asset(created_at,id)
    WHERE status='READY' AND purpose IN ('DEMAND_EVIDENCE','WORK_ORDER_EVIDENCE');
CREATE INDEX idx_media_retention_retry ON media_asset(id)
    WHERE retention_expired_at IS NOT NULL AND object_deleted_at IS NULL;
CREATE INDEX idx_cart_media_retention ON shopping_cart_item_media(org_id,media_id);
CREATE INDEX idx_order_media_retention ON order_item_media(org_id,media_id);
CREATE INDEX idx_evidence_media_retention ON work_order_evidence(org_id,media_id);
CREATE INDEX idx_previous_evidence_retention ON work_order_event(org_id,((note::jsonb)->>'previousMediaId'))
    WHERE event_code IN ('EVIDENCE_REPLACED','EVIDENCE_REMOVED');

CREATE FUNCTION media_retention_order_ids(asset_org BIGINT, asset_id BIGINT)
RETURNS TABLE(order_id BIGINT) LANGUAGE SQL STABLE AS $$
    SELECT item.order_id
    FROM order_item_media ref
    JOIN order_item item ON item.id=ref.order_item_id AND item.org_id=ref.org_id
    WHERE ref.org_id=asset_org AND ref.media_id=asset_id
    UNION
    SELECT history.order_id
    FROM order_demand_history_media ref
    JOIN order_demand_history history ON history.id=ref.history_id
    WHERE history.org_id=asset_org AND ref.media_id=asset_id
    UNION
    SELECT work.order_id
    FROM work_order_evidence ref
    JOIN work_order work ON work.id=ref.work_order_id AND work.org_id=ref.org_id
    WHERE ref.org_id=asset_org AND ref.media_id=asset_id
    UNION
    SELECT work.order_id
    FROM work_order_event event
    JOIN work_order work ON work.id=event.work_order_id AND work.org_id=event.org_id
    WHERE event.org_id=asset_org AND event.event_code IN ('EVIDENCE_REPLACED','EVIDENCE_REMOVED')
      AND event.note::jsonb->>'previousMediaId'=asset_id::text
$$;

CREATE FUNCTION media_retention_due(asset_org BIGINT, asset_id BIGINT)
RETURNS BOOLEAN LANGUAGE SQL STABLE AS $$
    SELECT NOT EXISTS (
        SELECT 1 FROM shopping_cart_item_media
        WHERE org_id=asset_org AND media_id=asset_id
    ) AND NOT EXISTS (
        SELECT 1 FROM media_retention_order_ids(asset_org,asset_id) ref
        LEFT JOIN customer_order o ON o.id=ref.order_id AND o.org_id=asset_org
        WHERE COALESCE(CASE o.status
                WHEN 'COMPLETED' THEN o.completed_at
                WHEN 'CANCELLED' THEN o.cancelled_at
            END >= now()-interval '90 days', TRUE)
            OR o.media_retention_hold_reason IS NOT NULL
            OR EXISTS (SELECT 1 FROM order_support_request sr WHERE sr.org_id=asset_org
                       AND sr.order_id=ref.order_id AND (sr.status='PENDING' OR
                         (sr.status='APPROVED' AND NOT EXISTS (
                           SELECT 1 FROM work_order w WHERE w.org_id=asset_org AND w.id=sr.work_order_id
                             AND w.status IN ('FINISHED','FINISHED_WITH_REVIEW_EXCEPTION')
                             AND w.closed_at >= sr.handled_at))))
            OR EXISTS (SELECT 1 FROM payment_order p WHERE p.org_id=asset_org AND p.order_id=ref.order_id
                       AND (p.status='PENDING' OR p.last_error='LATE_PAYMENT_REQUIRES_REFUND'
                            OR EXISTS (SELECT 1 FROM payment_refund r WHERE r.payment_id=p.id
                                       AND r.org_id=asset_org AND r.status IN ('PROCESSING','ABNORMAL'))))
    )
$$;
