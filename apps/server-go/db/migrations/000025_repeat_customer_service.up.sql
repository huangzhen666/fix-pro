-- Each review/revisit may require a new customer-service decision. Keep every
-- decision for the timeline; work_order points to the latest decision.
ALTER TABLE customer_service_confirmation DROP CONSTRAINT uk_customer_service_confirmation_work_order;
CREATE INDEX idx_customer_service_confirmation_work_order ON customer_service_confirmation(org_id, work_order_id);
