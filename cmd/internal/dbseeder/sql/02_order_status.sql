insert into order_status (project_order_id, external_order_status_id, code, created_at)
values
    ('eLPCM14194304', (select eo.id from external_order_status eo where eo.project_order_id = 'eLPCM14194304' and eo.code = 'CREATED'), 'NEW', '2025-01-17T15:11:49Z'),
    ('eLPCM14194304', (select eo.id from external_order_status eo where eo.project_order_id = 'eLPCM14194304' and eo.code = 'UAS_ASSEMBLED'), 'ASSEMBLED', '2025-01-17T15:19:49Z'),
    ('eLPCM14194304', (select eo.id from external_order_status eo where eo.project_order_id = 'eLPCM14194304' and eo.code = 'COMPLETED'), 'COMPLETED', '2025-01-17T15:21:49Z');
insert into order_status (project_order_id, external_order_status_id, code, created_at)
values
    ('eLPCM14194305', (select eo.id from external_order_status eo where eo.project_order_id = 'eLPCM14194305' and eo.code = 'CREATED'), 'NEW', '2025-01-17T15:11:49Z'),
    ('eLPCM14194305', (select eo.id from external_order_status eo where eo.project_order_id = 'eLPCM14194305' and eo.code = 'CANCELED'), 'CANCELED', '2025-01-17T15:19:49Z');
insert into order_status (project_order_id, external_order_status_id, code, created_at)
values
    ('eLPPM14194306', (select eo.id from external_order_status eo where eo.project_order_id = 'eLPPM14194306' and eo.code = 'CREATED'), 'NEW', '2025-01-17T15:11:49Z');

-- данные для тестирования возврата
INSERT INTO public.order_status (project_order_id, external_order_status_id, code, created_at)
SELECT 'eVPCM14194307', eos.id, 'COMPLETED', '2025-11-14 16:12:04.173' FROM public.external_order_status eos WHERE eos.project_order_id = 'eVPCM14194307' AND eos.provider = 'PROJECT-OMS' AND eos.code = 'CHANGE_STATUS';

INSERT INTO public.order_status (project_order_id, external_order_status_id, code, created_at)
SELECT 'eVPCM14194308', eos.id, 'COMPLETED', '2025-11-14 16:12:04.173' FROM public.external_order_status eos WHERE eos.project_order_id = 'eVPCM14194308' AND eos.provider = 'PROJECT-OMS' AND eos.code = 'CHANGE_STATUS';

INSERT INTO public.order_status (project_order_id, external_order_status_id, code, created_at)
SELECT 'eVPCM14194309', eos.id, 'COMPLETED', '2025-11-14 16:12:04.173' FROM public.external_order_status eos WHERE eos.project_order_id = 'eVPCM14194309' AND eos.provider = 'PROJECT-OMS' AND eos.code = 'CHANGE_STATUS';

INSERT INTO public.order_status (project_order_id, external_order_status_id, code, created_at)
SELECT 'eVPCM14194310', eos.id, 'COMPLETED', '2025-11-14 16:12:04.173' FROM public.external_order_status eos WHERE eos.project_order_id = 'eVPCM14194310' AND eos.provider = 'PROJECT-OMS' AND eos.code = 'CHANGE_STATUS';
