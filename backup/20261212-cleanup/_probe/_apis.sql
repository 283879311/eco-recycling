SELECT id, path, action, title, handle FROM sys_api WHERE path LIKE '%biz-order%' ORDER BY id;
SELECT id, path, action, title FROM sys_api WHERE path LIKE '%biz%' ORDER BY id LIMIT 60;
SHOW INDEX FROM biz_order;
SELECT order_no FROM biz_order WHERE deleted_at=0 ORDER BY order_no DESC LIMIT 5;
