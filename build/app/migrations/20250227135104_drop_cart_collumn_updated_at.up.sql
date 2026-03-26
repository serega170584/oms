begin;
alter table cart drop column if exists updated_at;
commit;
