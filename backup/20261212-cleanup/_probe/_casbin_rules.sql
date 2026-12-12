SHOW TABLES LIKE 'casbin%';
SELECT * FROM casbin_rule WHERE v0 IN ('admin','driver') ORDER BY ptype,v0,v1,v2 LIMIT 120;
SELECT COUNT(*) AS total_rules FROM casbin_rule;
SELECT '--- biz-order rules ---' AS section;
SELECT * FROM casbin_rule WHERE v1 LIKE '%biz-order%' ORDER BY v0,v1,v2;
