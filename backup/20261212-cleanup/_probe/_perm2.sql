SET NAMES utf8mb4;
SELECT * FROM sys_menu WHERE permission LIKE '%bizOrder%' OR permission LIKE '%biz-order%' LIMIT 30;
SELECT COLUMN_NAME FROM information_schema.COLUMNS WHERE TABLE_SCHEMA='goadmin' AND TABLE_NAME='sys_menu' AND COLUMN_NAME LIKE '%perm%' OR (TABLE_SCHEMA='goadmin' AND TABLE_NAME='sys_menu' AND COLUMN_NAME LIKE '%id%');
