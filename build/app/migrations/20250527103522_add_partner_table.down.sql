BEGIN;

DROP INDEX IF EXISTS project_order_partner_order_id_partner_id_idx;

ALTER TABLE project_order DROP COLUMN partner_order_id;

ALTER TABLE partner DROP CONSTRAINT partner_code_name_unique_key;

DROP TABLE IF EXISTS partner;

COMMIT;
