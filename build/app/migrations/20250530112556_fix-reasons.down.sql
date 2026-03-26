begin;
update dictionary_reasons set category = 'DISTR' where code = 'THE_PARTNER_DID_NOT_PROCESS_THE_ORDER';
delete from dictionary_reasons where code = 'CANCEL_BY_SPECIALIST_NO_ONE_POSITION_IN_ORDER';
commit;
