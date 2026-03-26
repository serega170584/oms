BEGIN;

CREATE TABLE IF NOT EXISTS partner
(
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    code TEXT NOT NULL,
    name TEXT NOT NULL
);

COMMENT ON table partner IS 'Партнеры';
COMMENT ON COLUMN partner.code IS 'Код партнера';
COMMENT ON COLUMN partner.name IS 'Имя партнера';


ALTER TABLE partner ADD CONSTRAINT partner_code_name_unique_key UNIQUE (code, name);

ALTER TABLE project_order ADD COLUMN partner_order_id TEXT;
COMMENT ON COLUMN project_order.partner_order_id IS 'Номер заказа на стороне партнера';

CREATE INDEX IF NOT EXISTS project_order_partner_order_id_partner_id_idx on project_order (partner_order_id, partner_id);

COMMIT;
