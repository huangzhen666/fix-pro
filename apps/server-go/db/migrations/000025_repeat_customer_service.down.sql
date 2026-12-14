-- Adding the constraint fails safely if multiple decisions already exist.
ALTER TABLE customer_service_confirmation ADD CONSTRAINT uk_customer_service_confirmation_work_order UNIQUE(org_id, work_order_id);
DROP INDEX idx_customer_service_confirmation_work_order;
