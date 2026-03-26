begin;

create table courier_returns_of_orders
(
    project_order_id text                      not null,
    cart_id         bigint                    not null,
    store_code      text                      not null,
    sid             text                      not null,
    items_list      jsonb                     not null,
    total_sum       bigint                    not null,
    discount_total  bigint                    not null,
    created_at      timestamptz default now() not null,
    constraint courier_returns_of_orders_pkey
        primary key (cart_id, project_order_id)
) partition by range (project_order_id);

comment on table courier_returns_of_orders is 'Данные о товарах при обратной логистике';
comment on column courier_returns_of_orders.project_order_id is 'Номер заказа';
comment on column courier_returns_of_orders.cart_id is 'Идентификатор корзины';
comment on column courier_returns_of_orders.store_code is 'Код магазина';
comment on column courier_returns_of_orders.sid is 'Уникальный идентификатор аптеки в государственной системе маркировки';
comment on column courier_returns_of_orders.items_list is 'Корзина заказа с информацией о возврате';
comment on column courier_returns_of_orders.total_sum is 'Сумма заказа';
comment on column courier_returns_of_orders.discount_total is 'Скидка заказа';
comment on column courier_returns_of_orders.created_at is 'Дата создания';

create table if not exists courier_returns_of_orders_default
    partition of courier_returns_of_orders
    default;

commit;
