SET NAMES utf8mb4;
SELECT r.role_id,r.role_name,r.admin,COUNT(rm.menu_id) AS menu_count FROM sys_role r LEFT JOIN sys_role_menu rm ON rm.role_id=r.role_id GROUP BY r.role_id,r.role_name,r.admin;
SELECT m.menu_id,m.menu_name,m.title,m.permission FROM sys_menu m JOIN sys_role_menu rm ON rm.menu_id=m.menu_id WHERE rm.role_id=2 AND (m.permission LIKE '%biz%' OR m.menu_name LIKE '%Biz%') ORDER BY m.menu_id;
SELECT ptype,v0,v1,v2 FROM casbin_rule ORDER BY v0,v1,v2;
