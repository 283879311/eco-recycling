DESCRIBE sys_menu_api_rule;
SELECT * FROM sys_menu_api_rule ORDER BY menu_id LIMIT 100;
DESCRIBE sys_app_casbin_grant;
SELECT * FROM sys_app_casbin_grant LIMIT 100;
SELECT menu_id, parent_id, menu_name, title, path, menu_type, action, permission, component FROM sys_menu WHERE deleted_at=0 ORDER BY menu_id;
