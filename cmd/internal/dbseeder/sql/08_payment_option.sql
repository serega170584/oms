insert into public.payment_option (project_order_id, method, method_id)
values ('eLPCM14194304', 'CARD', '0194a7fd-7877-725d-be15-5f7653e24c08'),
       ('eLPCM14194305', 'CARD', '0194a7fd-7877-725d-be15-608764f35d19'),
       ('eLPPM14194306', 'CASHIER', null);

-- данные для тестирования возврата
INSERT INTO public.payment_option (project_order_id,"method",method_id,created_at,issuance_code) VALUES
    ('eVPCM14194307','CARD','019a6d64-a165-71ed-88e4-0727ec5d65ee','2025-11-14 15:54:40.418','4107330719'),
    ('eVPCM14194308','CARD','019a6d64-a165-71ed-88e4-0727ec5d65ee','2025-11-14 15:54:40.418','4107330719'),
    ('eVPCM14194309','CARD','019a6d64-a165-71ed-88e4-0727ec5d65ee','2025-11-14 15:54:40.418','4107330719'),
    ('eVPCM14194310','CARD','019a6d64-a165-71ed-88e4-0727ec5d65ee','2025-11-14 15:54:40.418','4107330719');
