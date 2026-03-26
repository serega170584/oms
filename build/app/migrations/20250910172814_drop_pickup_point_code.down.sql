ALTER TABLE takeaway_option ADD COLUMN IF NOT EXISTS pickup_point_code text;

COMMENT ON COLUMN takeaway_option.pickup_point_code IS 'Код точки вывоза заказа дистрибьютора';
