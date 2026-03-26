begin;
alter table cart drop column if exists sid;
commit;