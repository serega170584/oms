BEGIN;

INSERT INTO dictionary_reasons (code, provider, category, description)
VALUES
('THE_DISTRIBUTOR_CALL_CENTER', 'DISTR', 'DISTR', 'Дистрибьютор: Пользователь обратился в контактный центр дистрибьютора'),
('THE_DISTRIBUTOR_NOT_CLAIMED', 'DISTR', 'DISTR', 'Дистрибьютор: Не выкуплен'),
('THE_DISTRIBUTOR_SOLD_TO_STORE', 'DISTR', 'DISTR', 'Дистрибьютор: выкуплен аптекой');

COMMIT;
