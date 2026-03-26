begin;

alter table dictionary_reasons add column if not exists order_type text not null default 'PROJECT_CUSTOMER_PROJECT';
drop index dictionary_reasons_code_provider_idx;
create unique index dictionary_reasons_code_provider_order_type_idx
    on public.dictionary_reasons (code, provider, order_type);

commit;
