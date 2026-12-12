SET NAMES utf8mb4;
DESCRIBE sys_opera_log;
SELECT * FROM sys_opera_log ORDER BY oper_id DESC LIMIT 5;
SELECT COUNT(*) AS total FROM sys_opera_log;
