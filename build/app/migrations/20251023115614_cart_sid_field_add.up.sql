begin;
alter table cart add column if not exists sid text default '' not null;
commit;