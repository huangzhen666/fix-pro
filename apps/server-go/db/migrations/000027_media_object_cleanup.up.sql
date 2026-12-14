ALTER TABLE media_asset ADD COLUMN object_deleted_at TIMESTAMPTZ;
CREATE INDEX idx_media_pending_avatar_cleanup ON media_asset (id)
    WHERE purpose='CUSTOMER_AVATAR' AND status='VOID' AND object_deleted_at IS NULL;
