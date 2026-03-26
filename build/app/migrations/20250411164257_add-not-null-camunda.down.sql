begin;
alter table camunda_process
    alter column business_key drop not null;

alter table camunda_process
    alter column process_name drop not null;

alter table camunda_process
    alter column updated_at drop not null;
end;
