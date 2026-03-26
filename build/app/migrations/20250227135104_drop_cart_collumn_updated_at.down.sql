begin;
alter table cart add column if not exists updated_at timestamptz default now() not null;
commit;
