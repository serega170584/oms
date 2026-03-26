begin;

create table if not exists communication_tmp(
    id bigint generated always as identity,
    project_order_id text not null,
    name            text not null,
    phone           text not null,
    is_adult        boolean,
    user_id         text,
    email           text,
    constraint communication_tmp_pk primary key (id, project_order_id)
) partition by range (project_order_id);

comment on table communication_tmp is 'Детали о клиенте';
comment on column communication_tmp.name is 'Имя клиента';
comment on column communication_tmp.email is 'Почта клиента';
comment on column communication_tmp.phone is 'Номер телефона';
comment on column communication_tmp.is_adult is 'Признак совершеннолетия';
comment on column communication_tmp.user_id is 'Клиентская карточка';

create index if not exists communication_tmp_project_order_id_idx
    on communication_tmp (project_order_id desc);

create unique index if not exists communication_tmp_option_pk
    on communication_tmp (project_order_id);


create table if not exists communication_tmp_default
    partition of communication_tmp
        DEFAULT;

create table if not exists communication_tmp_02_2025
    partition of communication_tmp
        FOR VALUES FROM ('eM') TO ('eN');

create table if not exists communication_tmp_03_2025
    partition of communication_tmp
        FOR VALUES FROM ('eN') TO ('eO');

insert into communication_tmp(project_order_id, name, phone, is_adult, user_id, email)
select project_order_id, name, phone, is_adult, user_id, email from communication;

drop table communication;

alter table communication_tmp rename to communication;
alter table communication_tmp_default rename to communication_default;
alter table communication_tmp_02_2025 rename to communication_02_2025;
alter table communication_tmp_03_2025 rename to communication_03_2025;

commit;
