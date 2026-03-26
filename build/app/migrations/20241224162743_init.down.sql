begin;

drop table if exists camunda_process;

drop table if exists communication;

drop table if exists collect_option;

drop table if exists cart;

drop table if exists external_order_status;

drop table if exists dictionary_reasons;

drop table if exists order_status;

drop table if exists operator;

drop table if exists project_order;

drop table if exists source_option;

drop table if exists takeaway_option;

drop table if exists payment_option;

drop sequence if exists OrderIDRefSequence;

drop function if exists add_suffix;

drop procedure if exists create_camunda_process_partition;

drop procedure if exists remove_old_camunda_partitions;

commit;
