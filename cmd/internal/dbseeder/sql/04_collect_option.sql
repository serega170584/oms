insert into collect_option (project_order_id, end_time_of_order_collection)
values ('eLPCM14194304', '2025-01-17T12:33:32Z'),
       ('eLPCM14194305', '2025-01-17T12:33:32Z'),
       ('eLPPM14194306', '2025-01-17T12:33:32Z');

-- данные для тестирования возврата
INSERT INTO public.collect_option (project_order_id,end_time_of_order_collection,assembly_completion_datetime,created_at) VALUES
    ('eVPCM14194307','2025-11-14 16:24:40.368',NULL,'2025-11-14 15:54:40.418'),
    ('eVPCM14194308','2025-11-14 16:24:40.368',NULL,'2025-11-14 15:54:40.418'),
    ('eVPCM14194309','2025-11-14 16:24:40.368',NULL,'2025-11-14 15:54:40.418'),
    ('eVPCM14194310','2025-11-14 16:24:40.368',NULL,'2025-11-14 15:54:40.418');
