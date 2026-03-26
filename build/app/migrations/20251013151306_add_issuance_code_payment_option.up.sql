alter table payment_option
    add column if not exists issuance_code text;

