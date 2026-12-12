DELETE FROM biz_community WHERE id = 9001;
DELETE FROM biz_order WHERE id = 9001;
DELETE FROM biz_order_load_record WHERE id IN (9001, 9002);
SELECT (SELECT COUNT(*) FROM biz_community) AS stations, (SELECT COUNT(*) FROM biz_order) AS orders, (SELECT COUNT(*) FROM biz_order_load_record) AS loads, (SELECT COUNT(*) FROM biz_region) AS regions;
