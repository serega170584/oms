BEGIN;

INSERT INTO dictionary_reasons (code, provider, category, description)
VALUES
('TECHNICAL_PROBLEM_ORDER_NOT_FALL_TO_DISTR_ADAPTER', 'PROJECT-OMS', 'TECHNICAL', 'Техническая проблема: заказ не упал в дистрибьютор адаптер'),
('THE_PRODUCT_IS_NOT_AVAILABLE_FROM_THE_DISTRIBUTOR', 'DISTR', 'DISTR', 'Дистрибьютор: Товара нет у дистрибьютора'),
('THE_DISTRIBUTOR_COULD_NOT_DELIVER_THE_ORDER', 'DISTR', 'DISTR', 'Дистрибьютор: Не смог доставить заказ');

COMMIT;
