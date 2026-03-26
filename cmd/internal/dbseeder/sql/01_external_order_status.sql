insert into external_order_status (project_order_id, provider, code, provider_status_datetime, created_at)
values
        ('eLPCM14194304', 'PROJECT-OMS', 'CREATED', '2025-01-16 16:50:30','2025-01-16 16:50:30'),
        ('eLPCM14194304', 'UAS', 'UAS_ASSEMBLED', '2025-01-16 16:55:30','2025-01-16 16:55:30'),
        ('eLPCM14194304', 'UAS', 'PUCKPUCKING', '2025-01-16 16:59:30','2025-01-16 16:59:30'),
        ('eLPCM14194304', 'PROJECT-OMS', 'COMPLETED', '2025-01-16 17:10:30','2025-01-16 17:10:30');
insert into external_order_status (project_order_id, provider, code, dictionary_reasons_id, operator_id, comment, provider_status_datetime, created_at)
values
    ('eLPCM14194305', 'PROJECT-OMS', 'CREATED', null,null, null,'2025-01-16 16:50:30','2025-01-16 16:50:30'),
    ('eLPCM14194305', 'CALLCENTER', 'CANCELED', 5, 1, 'ля-ля-тополя','2025-01-16 16:55:30','2025-01-16 16:55:30');
insert into external_order_status (project_order_id, provider, code, dictionary_reasons_id, operator_id, comment, provider_status_datetime, created_at)
values
    ('eLPPM14194306', 'PROJECT-OMS', 'CREATED', null,null, null,'2025-01-16 16:50:30','2025-01-16 16:50:30');

-- данные для тестирования возврата
INSERT INTO public.external_order_status (project_order_id,provider,code,provider_status_datetime,"comment",dictionary_reasons_id,operator_id,created_at) VALUES
    ('eVPCM14194307','PROJECT-OMS','CHANGE_STATUS',NULL,NULL,NULL,NULL,'2025-11-14 16:12:04.173'),
    ('eVPCM14194308','PROJECT-OMS','CHANGE_STATUS',NULL,NULL,NULL,NULL,'2025-11-14 16:12:04.173'),
    ('eVPCM14194309','PROJECT-OMS','CHANGE_STATUS',NULL,NULL,NULL,NULL,'2025-11-14 16:12:04.173'),
    ('eVPCM14194310','PROJECT-OMS','CHANGE_STATUS',NULL,NULL,NULL,NULL,'2025-11-14 16:12:04.173');

