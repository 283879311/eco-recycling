SET NAMES utf8mb4;
DESCRIBE sys_role;
SELECT * FROM sys_role WHERE deleted_at=0;
DESCRIBE sys_user;
SELECT * FROM sys_user WHERE deleted_at=0 LIMIT 10;
DESCRIBE sys_oper_log;
SELECT COUNT(*) AS log_total FROM sys_oper_log;
