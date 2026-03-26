begin;

create table delivery_option
(
    id                     bigint generated always as identity not null,
    project_order_id        text                                not null,
    type                   text                                not null,
    slot_delivery_from     timestamptz,
    slot_delivery_to       timestamptz,
    created_at             timestamptz default now()           not null,
    address                jsonb,
    contactless            boolean     default false,
    promised_delivery_time timestamptz,
    constraint delivery_option_pkey
        primary key (id, project_order_id)
) partition by RANGE (project_order_id);

comment on table delivery_option is 'Опции доставки по заказу';
comment on column delivery_option.id is 'Идентификатор';
comment on column delivery_option.project_order_id is 'Номер заказа';
comment on column delivery_option.type is 'Тип';
comment on column delivery_option.slot_delivery_from is 'Время начала доставки';
comment on column delivery_option.slot_delivery_to is 'Время окончания доставки';
comment on column delivery_option.created_at is 'Дата создания';
comment on column delivery_option.address is 'Адрес';
comment on column delivery_option.contactless is 'Признак бесконтактная доставка';
comment on column delivery_option.promised_delivery_time is 'Ориентировочное время доставки';

create table if not exists delivery_option_default
    partition of delivery_option
        DEFAULT;

alter table cart add column dimensions jsonb;
comment on column cart.dimensions is 'Весогабаритные характеристики заказа';

alter table collect_option add column replacement_strategy text;
comment on column collect_option.replacement_strategy is 'Стратегия замен';

commit;