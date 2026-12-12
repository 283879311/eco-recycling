SET NAMES utf8mb4;
SHOW TABLES LIKE '%casbin%';
SELECT ptype,v0,v1,v2 FROM casbin_rule WHERE v1 LIKE '%bizOrder%' OR v2 LIKE '%bizOrder%' ORDER BY v1,v2 LIMIT 100;
