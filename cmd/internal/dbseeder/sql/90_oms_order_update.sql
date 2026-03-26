update project_order set cart_id = (select c.id from cart c where c.project_order_id = 'eLPCM14194304'),
                     status_id = (select s.id from order_status s where s.project_order_id = 'eLPCM14194304' ORDER BY s.created_at DESC LIMIT 1)
where project_order.id = 'eLPCM14194304';
update project_order set cart_id = (select c.id from cart c where c.project_order_id = 'eLPCM14194305'),
                        status_id = (select s.id from order_status s where s.project_order_id = 'eLPCM14194305' ORDER BY s.created_at DESC LIMIT 1)
where project_order.id = 'eLPCM14194305';
update project_order set cart_id = (select c.id from cart c where c.project_order_id = 'eLPPM14194306'),
                        status_id = (select s.id from order_status s where s.project_order_id = 'eLPPM14194306' ORDER BY s.created_at DESC LIMIT 1)
where project_order.id = 'eLPPM14194306';

-- данные для тестирования возврата
UPDATE public.project_order po
SET cart_id = (SELECT c.id FROM public.cart c WHERE c.project_order_id = 'eVPCM14194307'),
    status_id = (SELECT os.id FROM public.order_status os WHERE os.project_order_id = 'eVPCM14194307' AND os.code = 'COMPLETED')
WHERE po.id = 'eVPCM14194307';

UPDATE public.project_order po
SET cart_id = (SELECT c.id FROM public.cart c WHERE c.project_order_id = 'eVPCM14194308'),
    status_id = (SELECT os.id FROM public.order_status os WHERE os.project_order_id = 'eVPCM14194308' AND os.code = 'COMPLETED')
WHERE po.id = 'eVPCM14194308';

UPDATE public.project_order po
SET cart_id = (SELECT c.id FROM public.cart c WHERE c.project_order_id = 'eVPCM14194309'),
    status_id = (SELECT os.id FROM public.order_status os WHERE os.project_order_id = 'eVPCM14194309' AND os.code = 'COMPLETED')
WHERE po.id = 'eVPCM14194309';

UPDATE public.project_order po
SET cart_id = (SELECT c.id FROM public.cart c WHERE c.project_order_id = 'eVPCM14194310'),
    status_id = (SELECT os.id FROM public.order_status os WHERE os.project_order_id = 'eVPCM14194310' AND os.code = 'COMPLETED')
    WHERE po.id = 'eVPCM14194310';
