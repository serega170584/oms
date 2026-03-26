insert into dictionary_reasons (code, provider, description, category)
values ('TECHNICAL_PROBLEM_ORDER_NOT_FALL_TO_PAYMENT_MODULE', 'PROJECT-OMS', 'Техническая проблема: не удалось отправить запрос в Payment', 'TECHNICAL');

insert into dictionary_reasons (code, provider, description, category)
values ('TECHNICAL_PROBLEM_NOT_PASSED_PAYMENT', 'PROJECT-OMS', 'Техническая проблема: запрос в Payment был отправлен, но ответа за отведенное время не получили', 'TECHNICAL');

insert into dictionary_reasons (code, provider, description, category)
values ('PAYMENT_WAS_NOT_PASSED_PROBLEM_ON_CUSTOMERS_SIDE', 'PAYMENT', 'Payment: запросы был отправлен успешно, но оплата не прошла', 'TECHNICAL');
