SELECT r.sys_menu_menu_id, r.sys_api_id, a.path, a.method, a.description FROM sys_menu_api_rule r LEFT JOIN sys_api a ON a.api_id=r.sys_api_id ORDER BY r.sys_menu_menu_id, r.sys_api_id LIMIT 100;
SELECT * FROM sys_app_casbin_grant LIMIT 100;
SELECT menu_id, parent_id, menu_name, title, path, menu_type, action, permission, component FROM sys_menu WHERE deleted_at=0 ORDER BY menu_id;
