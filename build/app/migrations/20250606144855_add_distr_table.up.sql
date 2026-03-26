BEGIN;

CREATE TABLE IF NOT EXISTS distributor
(
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    code TEXT NOT NULL,
    name TEXT NOT NULL
);

COMMENT ON table distributor IS 'Дистрибьюторы';
COMMENT ON COLUMN distributor.code IS 'Код дистрибьютора';
COMMENT ON COLUMN distributor.name IS 'Имя дистрибьютора';

ALTER TABLE distributor ADD CONSTRAINT distributor_code_name_unique_key UNIQUE (code, name);


ALTER TABLE project_order ADD COLUMN distributor_id bigint;
ALTER TABLE project_order ADD COLUMN distributor_order_id TEXT;

COMMENT ON COLUMN project_order.distributor_order_id IS 'Номер заказа на стороне дистрибьютора';

CREATE INDEX IF NOT EXISTS project_order_distributor_order_id_distributor_id_idx on project_order (distributor_order_id, distributor_id);

ALTER TABLE takeaway_option ADD COLUMN pickup_point_code TEXT;
COMMENT ON COLUMN takeaway_option.pickup_point_code IS 'Код точки вывоза заказа дистрибьютора';


COMMIT;
