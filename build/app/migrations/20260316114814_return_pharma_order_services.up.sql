alter table return_project_order
    add if not exists service jsonb;

comment on column return_project_order.service is 'Возвращенные услуги заказа';

