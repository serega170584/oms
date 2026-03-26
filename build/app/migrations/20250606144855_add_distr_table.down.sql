BEGIN;

ALTER TABLE takeaway_option DROP COLUMN pickup_point_code;

DROP INDEX IF EXISTS project_order_distributor_order_id_distributor_id_idx;

ALTER TABLE project_order DROP COLUMN distributor_id;
ALTER TABLE project_order DROP COLUMN distributor_order_id;

ALTER TABLE distributor DROP CONSTRAINT distributor_code_name_unique_key;

DROP TABLE IF EXISTS distributor;

COMMIT;
