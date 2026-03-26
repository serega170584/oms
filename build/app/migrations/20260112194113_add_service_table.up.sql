begin;

create table if not exists service
(
    id              bigint generated always as identity not null,
    project_order_id text                                not null,
    type            text                                not null,
    price           bigint                              not null,
    created_at      timestamptz default now()           not null,
    constraint service_new_pkey
        primary key (id, project_order_id)
)
    partition by RANGE (project_order_id);

comment on table service is 'Услуги по заказу';
comment on column service.id is 'Идентификатор услуги';
comment on column service.project_order_id is 'Номер заказа';
comment on column service.type is 'Тип услуги';
comment on column service.price is 'Цена услуги';
comment on column service.created_at is 'Дата создание услуги';

create table if not exists service_default
    partition of service
        DEFAULT;

create index if not exists service_parts_project_order_id_type_idx
    on service (project_order_id, type);

commit;
