begin;

drop index dictionary_reasons_code_provider_order_type_idx;
alter table dictionary_reasons drop order_type;
create unique index dictionary_reasons_code_provider_idx on dictionary_reasons (code, provider);

commit;
