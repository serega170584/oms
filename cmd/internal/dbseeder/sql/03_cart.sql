insert into cart (project_order_id, changes_from, store_code, item_list, total_sum)
values ('eLPCM14194304', 'CHECKOUT', 'TO12345',
        '[
            {"name": "Доктор МОМ","qnty": 3,"price": {"base": 100,"promo": 100,"action": 100},"article": "1234567890","discount": {  "action_amount": 0},"tax_type": "vat_20","total_sum": 300,"is_receipt": false,"is_online_available": false,"is_marking": null,"is_excis": null},
            {"name": "Таблетки чтоб не плакать","qnty": 11,"price": {"base": 500,"promo": 300,"action": 500},"article": "1234567999","discount": {  "action_amount": 2200},"tax_type": "vat_20","total_sum": 3300,"is_receipt": true,"is_online_available": false,"is_marking": null,"is_excis": null}
        ]',
        3600),
       ('eLPCM14194305', 'CHECKOUT', 'TO12345',
        '[
          {"name": "Доктор МОМ","qnty": 3,"price": {"base": 100,"promo": 100,"action": 100},"article": "1234567890","discount": {  "action_amount": 0},"tax_type": "vat_20","total_sum": 300,"is_receipt": false,"is_online_available": false,"is_marking": null,"is_excis": null},
          {"name": "Таблетки чтоб не плакать","qnty": 11,"price": {"base": 500,"promo": 300,"action": 500},"article": "1234567999","discount": {  "action_amount": 2200},"tax_type": "vat_20","total_sum": 3300,"is_receipt": true,"is_online_available": false,"is_marking": null,"is_excis": null}
        ]',
        3600),
       ('eLPPM14194306', 'CHECKOUT', 'TO12345',
        '[
          {"name": "Доктор МОМ","qnty": 3,"price": {"base": 100,"promo": 100,"action": 100},"article": "1234567890","discount": {  "action_amount": 0},"tax_type": "vat_20","total_sum": 300,"is_receipt": false,"is_online_available": false,"is_marking": null,"is_excis": null},
          {"name": "Таблетки чтоб не плакать","qnty": 11,"price": {"base": 500,"promo": 300,"action": 500},"article": "1234567999","discount": {  "action_amount": 2200},"tax_type": "vat_20","total_sum": 3300,"is_receipt": true,"is_online_available": false,"is_marking": null,"is_excis": null}
        ]',
        3600);

-- данные для тестирования возврата
INSERT INTO public.cart (project_order_id, changes_from, store_code, total_sum, item_list, discount_total, created_at,
                         sid)
VALUES ('eVPCM14194307', 'UAS', '901887', 241900,
        '[{"name": "Аспирин Экспресс таблетки шипучие 500мг 12шт", "qnty": 2, "price": {"base": 48500, "promo": 48500, "action": 48500}, "article": "7000000777", "marking": null, "discount": {"action_amount": 0}, "is_excis": false, "tax_type": "vat_10", "total_sum": 97000, "is_marking": true, "is_receipt": false, "is_online_available": true}, {"name": "Аспирин С таблетки шипучие 10шт", "qnty": 3, "price": {"base": 48300, "promo": 48300, "action": 48300}, "article": "7000003104", "marking": null, "discount": {"action_amount": 0}, "is_excis": false, "tax_type": "vat_10", "total_sum": 144900, "is_marking": true, "is_receipt": false, "is_online_available": true}]',
        0, '2025-11-14 16:11:59.081', '0010101001'),
       ('eVPCM14194308', 'UAS', '901887', 241900,
        '[{"name": "Аспирин Экспресс таблетки шипучие 500мг 12шт", "qnty": 2, "price": {"base": 48500, "promo": 48500, "action": 48500}, "article": "7000000777", "marking": null, "discount": {"action_amount": 0}, "is_excis": false, "tax_type": "vat_10", "total_sum": 97000, "is_marking": true, "is_receipt": false, "is_online_available": true}, {"name": "Аспирин С таблетки шипучие 10шт", "qnty": 3, "price": {"base": 48300, "promo": 48300, "action": 48300}, "article": "7000003104", "marking": null, "discount": {"action_amount": 0}, "is_excis": false, "tax_type": "vat_10", "total_sum": 144900, "is_marking": true, "is_receipt": false, "is_online_available": true}]',
        0, '2025-11-14 16:11:59.081', '0010101001'),
       ('eVPCM14194309', 'UAS', '901887', 241900,
        '[{"name": "Аспирин Экспресс таблетки шипучие 500мг 12шт", "qnty": 2, "price": {"base": 48500, "promo": 48500, "action": 48500}, "article": "7000000777", "marking": null, "discount": {"action_amount": 0}, "is_excis": false, "tax_type": "vat_10", "total_sum": 97000, "is_marking": true, "is_receipt": false, "is_online_available": true}, {"name": "Аспирин С таблетки шипучие 10шт", "qnty": 3, "price": {"base": 48300, "promo": 48300, "action": 48300}, "article": "7000003104", "marking": null, "discount": {"action_amount": 0}, "is_excis": false, "tax_type": "vat_10", "total_sum": 144900, "is_marking": true, "is_receipt": false, "is_online_available": true}]',
        0, '2025-11-14 16:11:59.081', '0010101001'),
       ('eVPCM14194310', 'UAS', '901887', 241900,
        '[{"name": "Аспирин Экспресс таблетки шипучие 500мг 12шт", "qnty": 2, "price": {"base": 48500, "promo": 48500, "action": 48500}, "article": "7000000777", "marking": null, "discount": {"action_amount": 0}, "is_excis": false, "tax_type": "vat_10", "total_sum": 97000, "is_marking": true, "is_receipt": false, "is_online_available": true}, {"name": "Аспирин С таблетки шипучие 10шт", "qnty": 3, "price": {"base": 48300, "promo": 48300, "action": 48300}, "article": "7000003104", "marking": null, "discount": {"action_amount": 0}, "is_excis": false, "tax_type": "vat_10", "total_sum": 144900, "is_marking": true, "is_receipt": false, "is_online_available": true}]',
        0, '2025-11-14 16:11:59.081', '0010101001');
