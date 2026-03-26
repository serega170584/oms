begin;

alter table camunda_process
    alter column business_key set not null;

alter table camunda_process
    alter column process_name set not null;

alter table camunda_process
    alter column updated_at set not null;

end;
