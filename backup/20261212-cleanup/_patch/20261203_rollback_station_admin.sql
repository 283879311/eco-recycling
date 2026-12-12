-- 回滚「站点管理员」角色。执行前先把已有 station_admin 账号改回 recycler，
-- 否则 sys_user 会指向一个不存在的角色，登录时取不到 role_key。
--
-- UPDATE sys_user SET role_id = 2
--   WHERE role_id = 4 AND deleted_at = 0;

DELETE FROM casbin_rule WHERE v0 = 'station_admin';
DELETE FROM sys_role_menu WHERE role_id = 4;
DELETE FROM sys_role WHERE role_id = 4 AND role_key = 'station_admin';
