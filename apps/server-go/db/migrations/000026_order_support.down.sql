DO $$
BEGIN
 IF EXISTS (SELECT 1 FROM order_support_request) THEN
  RAISE EXCEPTION 'Order support history exists and must be preserved';
 END IF;
END $$;
DROP TABLE order_support_request;
ALTER TABLE service_sku_skill_requirement DROP COLUMN mandatory;
ALTER TABLE service_sku DROP COLUMN online_slot_limit;
