begin;

drop table if exists delivery_option;

alter table cart drop column if exists dimensions;
alter table collect_option drop column if exists replacement_strategy;

commit;