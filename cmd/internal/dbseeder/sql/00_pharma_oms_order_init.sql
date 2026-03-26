insert into project_order (id, order_type, shipping_type, user_id, user_cart_id, comment, order_life_time, cart_id, status_id, total_sum, discount_total, promo, bonus, created_at, updated_at)
values
        ('eLPCM1', 'PROJECT_CUSTOMER_PROJECT', 'TAKEAWAY', 'fa309b67-ef8c-429f-b706-5673aa16243a', 'd2189ba2-04f4-4ad8-9123-dde8f1d1be08', 'коммент_bla_bla','2025-01-19 23:59:59', null, null,
 3300, 1000,'{"code": "test_promo_code"}','{"paid": 1000}','2025-01-16 16:50:30','2025-01-16 16:50:30');
--eLPCM14194304
insert into project_order (id, order_type, shipping_type, user_id, user_cart_id, comment, order_life_time, cart_id, status_id, total_sum, discount_total, promo, bonus, created_at, updated_at)
values
    ('eLPCM1', 'PROJECT_CUSTOMER_PROJECT', 'TAKEAWAY', 'fa309b67-ef8c-429f-b706-5673aa27354b', 'd2189ba2-04f4-4ad8-9123-dde8f1d1be08', 'коммент','2025-01-19 23:59:59', null, null,
     3300, 1000,'{"code": "test_promo_code"}','{"paid": 1000}','2025-01-16 16:50:30','2025-01-16 16:50:30');
--eLPCM14194305
insert into project_order (id, order_type, shipping_type, partner_id, partner_order_id, comment, order_life_time, cart_id, status_id, total_sum, discount_total, promo, bonus, created_at, updated_at)
values
    ('eLPPM1', 'PROJECT_PARTNER_PROJECT', 'TAKEAWAY', 1, 'd2189ba2-04f4-4ad8-9123-dde8f1d1be08', 'коммент','2025-01-19 23:59:59', null, null,
     3300, 1000,'{"code": "test_promo_code"}','{"paid": 1000}','2025-01-16 16:50:30','2025-01-16 16:50:30');
--eLPPM14194306

-- данные для тестирования возврата
INSERT INTO public.project_order (id,shipping_type,order_type,user_id,user_cart_id,"comment",order_life_time,cart_id,status_id,partner_id,total_sum,discount_total,promo,bonus,price_type,created_at,updated_at,partner_order_id,distributor_id,distributor_order_id) VALUES
    ('eVPCM1','TAKEAWAY','PROJECT_CUSTOMER_PROJECT','4f2f7a9a-ebfb-4fa6-b8d3-a567ac9aeb26','e5264e6f-8265-4cdc-9e6e-0dba5db60d14','','2025-11-18 02:59:59.000',NULL,NULL,NULL,241900,0,NULL,NULL,NULL,'2025-11-14 15:54:40.418','2025-11-14 15:54:40.418',NULL,NULL,NULL);
-- eVPCM14194307
INSERT INTO public.project_order (id,shipping_type,order_type,user_id,user_cart_id,"comment",order_life_time,cart_id,status_id,partner_id,total_sum,discount_total,promo,bonus,price_type,created_at,updated_at,partner_order_id,distributor_id,distributor_order_id) VALUES
    ('eVPCM1','TAKEAWAY','PROJECT_CUSTOMER_PROJECT','4f2f7a9a-ebfb-4fa6-b8d3-a567ac9aeb26','e5264e6f-8265-4cdc-9e6e-0dba5db60d14','','2025-11-18 02:59:59.000',NULL,NULL,NULL,241900,0,NULL,NULL,NULL,'2025-11-14 15:54:40.418','2025-11-14 15:54:40.418',NULL,NULL,NULL);
-- eVPCM14194308
INSERT INTO public.project_order (id,shipping_type,order_type,user_id,user_cart_id,"comment",order_life_time,cart_id,status_id,partner_id,total_sum,discount_total,promo,bonus,price_type,created_at,updated_at,partner_order_id,distributor_id,distributor_order_id) VALUES
    ('eVPCM1','TAKEAWAY','PROJECT_CUSTOMER_PROJECT','4f2f7a9a-ebfb-4fa6-b8d3-a567ac9aeb26','e5264e6f-8265-4cdc-9e6e-0dba5db60d14','','2025-11-18 02:59:59.000',NULL,NULL,NULL,241900,0,NULL,NULL,NULL,'2025-11-14 15:54:40.418','2025-11-14 15:54:40.418',NULL,NULL,NULL);
-- eVPCM14194309
INSERT INTO public.project_order (id,shipping_type,order_type,user_id,user_cart_id,"comment",order_life_time,cart_id,status_id,partner_id,total_sum,discount_total,promo,bonus,price_type,created_at,updated_at,partner_order_id,distributor_id,distributor_order_id) VALUES
    ('eVPCM1','TAKEAWAY','PROJECT_CUSTOMER_PROJECT','4f2f7a9a-ebfb-4fa6-b8d3-a567ac9aeb26','e5264e6f-8265-4cdc-9e6e-0dba5db60d14','','2025-11-18 02:59:59.000',NULL,NULL,NULL,241900,0,NULL,NULL,NULL,'2025-11-14 15:54:40.418','2025-11-14 15:54:40.418',NULL,NULL,NULL);
-- eVPCM14194310
