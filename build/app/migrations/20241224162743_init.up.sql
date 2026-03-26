begin;

create table if not exists camunda_process
(
    id                  bigint generated always as identity,
    business_key        text,
    payload             jsonb,
    tenant_id           text,
    process_name        text,
    process_instance_id uuid,
    created_at          timestamptz default now(),
    updated_at          timestamptz default now(),
    started_at          timestamptz,
    finished_at         timestamptz,
    constraint camunda_process_pk
        primary key (id, created_at)
)
    partition by range (created_at);

create index camunda_process_business_key_index
    on camunda_process (business_key);

create index camunda_process_combined_index
    on camunda_process (business_key asc, tenant_id asc, process_name asc, created_at desc);

create index camunda_process_created_at_started_at_index
    on camunda_process (created_at, started_at);

create index camunda_process_finished_at_updated_at_index
    on camunda_process (finished_at, updated_at);

create table camunda_process_default
    partition of camunda_process
        DEFAULT;

CREATE SEQUENCE if not exists OrderIDRefSequence
    AS bigint
    START WITH 4194304
    INCREMENT BY 1;

CREATE OR REPLACE FUNCTION add_suffix()
    RETURNS TRIGGER AS
$$
BEGIN
    NEW.id := NEW.id || nextval('OrderIDRefSequence');
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

create table if not exists project_order
(
    id              text                      not null
        primary key,
    source_type     text                      not null,
    shipping_type   text                      not null,
    order_type      text                      not null,
    user_id         text,
    user_cart_id    text,
    comment         text,
    order_life_time timestamptz               not null,
    cart_id         bigint,
    status_id       bigint,
    partner_id      bigint,
    total_sum       bigint                    not null,
    discount_total  bigint,
    promo           jsonb,
    bonus           jsonb,
    price_type      text,
    created_at      timestamptz default now() not null,
    updated_at      timestamptz default now() not null
) partition by range (id);

comment on column project_order.source_type is 'Источник заказа';
comment on column project_order.shipping_type is 'Тип доставки';
comment on column project_order.user_cart_id is 'id магнитовского клиента';
comment on column project_order.comment is 'Комментарии';
comment on column project_order.order_life_time is 'Время жизни заказа';
comment on column project_order.total_sum is 'Сумма заказа';
comment on column project_order.discount_total is 'Скидка всего заказа';
comment on column project_order.promo is 'Примененный промокод';
comment on column project_order.bonus is 'Кол-во баллов лояльности';

create table project_order_default partition of project_order default;

create index if not exists project_order_created_at_idx
    on project_order (created_at desc);

create index if not exists project_order_cart_id_idx
    on project_order (cart_id desc);

create index if not exists project_order_partner_id_idx
    on project_order (partner_id);

create index if not exists project_order_status_id_idx
    on project_order (status_id);

create index if not exists project_order_user_cart_id_idx
    on project_order (user_cart_id);

CREATE TRIGGER add_sequence
    BEFORE INSERT
    ON project_order
    FOR EACH ROW
EXECUTE FUNCTION add_suffix();

create table if not exists source_option
(
    id              bigint generated always as identity,
    project_order_id text                      not null,
    source_name     text                      not null,
    app_name        text,
    device_id       text,
    os              text,
    version         text,
    created_at      timestamptz default now() not null,
    constraint source_option_new_pkey
        primary key (id, project_order_id)
)
    partition by RANGE (project_order_id);

comment on table source_option is 'Источник заказа';
comment on column source_option.app_name is 'Имя приложения';
comment on column source_option.device_id is 'ID устройства';
comment on column source_option.os is 'ОС устройства';
comment on column source_option.version is 'Версия приложения';

create table if not exists source_option_default
    partition of source_option
        DEFAULT;

create index if not exists source_option_parts_project_order_id_idx
    on source_option (project_order_id);

create table if not exists communication
(
    project_order_id text not null
        constraint communication_new_pkey
            primary key,
    name            text not null,
    phone           text not null,
    is_adult        boolean,
    user_id         text,
    email           text
)
    partition by RANGE (project_order_id);

comment on table communication is 'Детали о клиенте';
comment on column communication.name is 'Имя клиента';
comment on column communication.email is 'Почта клиента';
comment on column communication.phone is 'Номер телефона';
comment on column communication.is_adult is 'Признак совершеннолетия';
comment on column communication.user_id is 'Клиентская карточка';

create table if not exists communication_default
    partition of communication
        DEFAULT;

create index if not exists communication_project_order_id_idx
    on communication (project_order_id desc);

create unique index if not exists communication_option_pk
    on communication (project_order_id);

create table if not exists takeaway_option
(
    id                 bigint generated always as identity not null,
    project_order_id    text,
    slot_datetime_from timestamptz                         not null,
    slot_datetime_to   timestamptz                         not null,
    created_at         timestamptz default now()           not null,
    constraint takeaway_option_new_pkey
        primary key (id, project_order_id)
)
    partition by RANGE (project_order_id);

comment on table takeaway_option is 'Детали самовывоза';
comment on column takeaway_option.slot_datetime_from is 'Начало слота самовывоза';
comment on column takeaway_option.slot_datetime_to is 'Конец слота самовывоза';

create table if not exists takeaway_option_default
    partition of takeaway_option
        DEFAULT;

create index takeaway_option_parts_project_order_id_idx
    on takeaway_option (project_order_id);

create table if not exists collect_option
(
    id                           bigint generated always as identity not null,
    project_order_id              text,
    end_time_of_order_collection timestamptz                         not null,
    assembly_completion_datetime timestamptz,
    created_at                   timestamptz default now()           not null,
    constraint collect_option_new_pkey
        primary key (id, project_order_id)
)
    partition by RANGE (project_order_id);

comment on table collect_option is 'Детали сборки';
comment on column collect_option.end_time_of_order_collection is 'Время к которому закончить сборку';
comment on column collect_option.assembly_completion_datetime is 'Реальное время окончания сборки';

create table if not exists collect_option_default
    partition of collect_option
        DEFAULT;

create index collect_option_parts_project_order_id_idx
    on collect_option (project_order_id);

create table if not exists cart
(
    id              bigint generated always as identity not null,
    project_order_id text                                not null,
    changes_from    text,
    store_code      text                                not null,
    item_list       jsonb                               not null,
    total_sum       bigint                              not null,
    discount_total  bigint,
    created_at      timestamptz default now()           not null,
    updated_at      timestamptz default now()           not null,
    constraint cart_new_pkey
        primary key (id, project_order_id)
)
    partition by RANGE (project_order_id);

comment on table cart is 'Корзина';
comment on column cart.changes_from is 'Источник изменений';
comment on column cart.store_code is 'Код магазина';
comment on column cart.item_list is 'Состав корзины';
comment on column cart.total_sum is 'Стоимость корзины';
comment on column cart.discount_total is 'Скидка по корзине';

create table if not exists cart_default
    partition of cart
        DEFAULT;

create index cart_parts_project_order_id_idx
    on cart (project_order_id);

create table if not exists external_order_status
(
    id                       bigint generated always as identity not null,
    project_order_id          text                                not null,
    provider                 text                                not null,
    code                     text                                not null,
    provider_status_datetime timestamptz,
    comment                  text,
    dictionary_reasons_id    bigint,
    operator_id              bigint,
    created_at               timestamptz default now()           not null,
    constraint external_order_status_new_pkey
        primary key (id, project_order_id)
)
    partition by RANGE (project_order_id);

comment on table external_order_status is 'История статусов';
comment on column external_order_status.provider is 'Источник статуса';
comment on column external_order_status.code is 'Код статуса';
comment on column external_order_status.dictionary_reasons_id is 'Ссылка на словарь причин';
comment on column external_order_status.comment is 'Комментарии';

create table if not exists external_order_status_default
    partition of external_order_status
        DEFAULT;

create index external_order_status_parts_ord_id_prov_code_prov_status_idx
    on external_order_status (project_order_id asc, provider asc, code asc, provider_status_datetime desc);

create table if not exists dictionary_reasons
(
    id          bigint generated always as identity primary key,
    code        text                      not null,
    provider    text                      not null,
    order_type  text                      not null,
    category    text,
    description text                      not null,
    created_at  timestamptz default now() not null,
    updated_at  timestamptz default now() not null,
    deleted_at  timestamptz
);

create unique index dictionary_reasons_code_provider_order_type_idx
    on dictionary_reasons (code, provider, order_type);

comment on table dictionary_reasons is 'Словарь причин отмены';
comment on column dictionary_reasons.code is 'Код причины';
comment on column dictionary_reasons.order_type is 'Тип заказа, к которому относится причина';
comment on column dictionary_reasons.category is 'Категория, к которой можно отнести причину';
comment on column dictionary_reasons.description is 'Детальное описание';

create table order_status
(
    id                       bigint generated always as identity not null,
    project_order_id          text                                not null,
    external_order_status_id bigint                              not null,
    code                     text                                not null,
    created_at               timestamptz default now()           not null,
    constraint order_status_new_pkey
        primary key (id, project_order_id)
)
    partition by RANGE (project_order_id);

comment on table order_status is 'Статус заказа';
comment on column order_status.external_order_status_id is 'Ссылка на внешний статус';
comment on column order_status.code is 'Внутренний код статуса';

create table order_status_default
    partition of order_status
        DEFAULT;

create index order_status_parts_external_status_id_idx
    on order_status (external_order_status_id);

create index order_status_parts_status_code_idx
    on order_status (code);

create index order_status_parts_created_at_idx
    on order_status (created_at desc);

create index order_status_parts_project_order_id_idx
    on order_status (project_order_id);

create table operator
(
    id         bigint generated always as identity,
    email      text not null,
    token      text,
    created_at timestamptz default now(),
    constraint operator_new_pkey primary key (id)
);

comment on table operator is 'Операторы';
comment on column operator.email is 'Почта оператора';
comment on column operator.token is 'Токен';

create table if not exists payment_option
(
    id              bigint generated always as identity not null,
    project_order_id text                                not null,
    method          text                                not null,
    method_id       text,
    created_at      timestamptz default now()           not null,
    constraint payment_option_new_pkey
        primary key (id, project_order_id)
)
    partition by RANGE (project_order_id);

comment on table payment_option is 'Детали оплаты';
comment on column payment_option.method is 'Метод оплаты';
comment on column payment_option.method_id is 'ID метод оплаты';

create table if not exists payment_option_default
    partition of payment_option
        DEFAULT;

create index if not exists payment_option_id_idx
    on payment_option (id);

create index if not exists payment_option_parts_order_id_idx
    on payment_option (project_order_id);

create procedure create_camunda_process_partition(IN partition_month date)
    language plpgsql
as
$$
BEGIN
    EXECUTE format(
            $i$
        CREATE TABLE IF NOT EXISTS "camunda_process_%1$s" PARTITION OF camunda_process
        FOR VALUES FROM (%2$L) TO (%3$L);
    $i$, TO_CHAR(partition_month, 'mm_yyyy'), date_trunc('MONTH', partition_month), date_trunc('MONTH', (partition_month + interval '1 month')::date));
END;
$$;

create procedure remove_old_camunda_partitions()
    language plpgsql
as
$$
DECLARE
    current_month_partition TEXT := 'camunda_process_' || TO_CHAR(NOW(), 'mm_yyyy');
    old_partition_name TEXT;
BEGIN
    LOCK TABLE camunda_process IN EXCLUSIVE MODE;

    FOR old_partition_name IN
        SELECT child.relname
        FROM pg_inherits
                 JOIN pg_class parent            ON pg_inherits.inhparent = parent.oid
                 JOIN pg_class child             ON pg_inherits.inhrelid   = child.oid
                 JOIN pg_namespace nmsp_parent   ON nmsp_parent.oid  = parent.relnamespace
                 JOIN pg_namespace nmsp_child    ON nmsp_child.oid   = child.relnamespace
        WHERE parent.relname = 'camunda_process'
          AND child.relname < current_month_partition
        LOOP
            EXECUTE format($i$ DROP TABLE %1$s; $i$, old_partition_name);
        END LOOP;
END;
$$;

call create_camunda_process_partition(now()::date);

commit;
