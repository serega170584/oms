insert into dictionary_reasons (code, provider, description, category)
values ('ORDER_OUT_OF_STORE', 'DELIVERY_SERVICE', 'Delivery service: Сервис не знает был ли заказ фактически выдан и не может вызвать курьера повторно', 'DELIVERY_SERVICE');

insert into dictionary_reasons (code, provider, description, category)
values ('OUT_OF_COURIER_SERVICES', 'DELIVERY_SERVICE', 'Delivery service: исчерпаны все возможные курьерские службы для доставки заказа', 'DELIVERY_SERVICE');

insert into dictionary_reasons (code, provider, description, category)
values ('ORDER_CANCELED_WITHOUT_RETURN_OCR_PICKUP_DENIED', 'DELIVERY_SERVICE', 'Delivery service: не выдают заказ', 'DELIVERY_SERVICE');

insert into dictionary_reasons (code, provider, description, category)
values ('ORDER_CANCELED_WITHOUT_RETURN_OCR_STORE_CLOSED', 'DELIVERY_SERVICE', 'Delivery service: магазин закрыт', 'DELIVERY_SERVICE');

insert into dictionary_reasons (code, provider, description, category)
values ('ORDER_CANCELED_WITHOUT_RETURN_OCR_ORDER_IS_DAMAGED', 'DELIVERY_SERVICE', 'Delivery service: заказ поврежден при доставке', 'DELIVERY_SERVICE');

insert into dictionary_reasons (code, provider, description, category)
values ('ORDER_CANCELED_WITHOUT_RETURN_OCR_COURIER_NO_CONTACT', 'DELIVERY_SERVICE', 'Delivery service: Курьер не выходит на связь', 'DELIVERY_SERVICE');

insert into dictionary_reasons (code, provider, description, category)
values ('ORDER_CANCELED_WITHOUT_RETURN_OCR_FAILED_TO_RETURN', 'DELIVERY_SERVICE', 'Delivery service: Курьер не смог вернуть заказ в ТО', 'DELIVERY_SERVICE');
