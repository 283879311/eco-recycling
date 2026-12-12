SET NAMES utf8mb4;
SELECT ptype,v0,v1,v2 FROM casbin_rule WHERE v1 LIKE '%biz%' OR v2 LIKE '%biz%' ORDER BY v1,v2 LIMIT 200;
SELECT * FROM sys_app_casbin_grant LIMIT 30;
SELECT COUNT(*) AS casbin_total FROM casbin_rule;
