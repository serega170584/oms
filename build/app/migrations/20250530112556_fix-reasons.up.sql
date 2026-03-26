begin;
update dictionary_reasons set category = 'PARTNER' where code = 'THE_PARTNER_DID_NOT_PROCESS_THE_ORDER';
insert into dictionary_reasons (code, provider, category, description)
values ('CANCEL_BY_SPECIALIST_NO_ONE_POSITION_IN_ORDER', 'CALLCENTER', 'TECHNICAL', 'Аптека: Нет товара на остатке');
commit;
