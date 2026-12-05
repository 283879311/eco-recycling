-- 站点员工（司机管理升级）迁移 · 2026-11-30
-- 幂等：表用 IF NOT EXISTS，数据用 INSERT IGNORE，更新用 WHERE 条件。
-- 执行方式：mysql -h127.0.0.1 -P33068 -u<user> -p<pwd> goadmin < migration_staff.sql

-- ---------------------------------------------------------------- 1. 员工-站点归属
-- 一个员工可属于多个站点；station_id 指向 biz_community.id。
CREATE TABLE IF NOT EXISTS biz_staff_station (
  id            bigint       NOT NULL AUTO_INCREMENT COMMENT '主键',
  user_id       bigint       NOT NULL COMMENT '员工用户ID sys_user.user_id',
  station_id    bigint       NOT NULL COMMENT '站点ID biz_community.id',
  status        tinyint      NOT NULL DEFAULT 1 COMMENT '1启用 0停用',
  create_by     bigint                DEFAULT NULL,
  update_by     bigint                DEFAULT NULL,
  created_at    datetime(3)           DEFAULT CURRENT_TIMESTAMP(3),
  updated_at    datetime(3)           DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at    bigint       NOT NULL DEFAULT 0 COMMENT '软删标记',
  PRIMARY KEY (id),
  UNIQUE KEY uk_user_station (user_id, station_id, deleted_at),
  KEY idx_station (station_id, deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='站点员工与站点归属关系';

-- ---------------------------------------------------------------- 2. 角色显示名
-- role_key 保持 driver 不动：司机端 DriverAuthenticator 与 casbin 都按 key 判定；
-- 只改 role_name，让界面显示为「回收站员工」。
UPDATE sys_role SET role_name = '回收站员工' WHERE role_key = 'driver';

-- ---------------------------------------------------------------- 3. 接口登记
INSERT IGNORE INTO sys_api (id, handle, title, path, type, action, app_code) VALUES
(9052, 'go-admin/app/biz/apis.AdminStaffApi.RemoveBatch',  '员工批量删除', '/api/v1/biz-staff',             'SYS', 'DELETE', ''),
(9053, 'go-admin/app/biz/apis.AdminStaffApi.UpdateStatus', '员工状态切换', '/api/v1/biz-staff/:id/status', 'SYS', 'PUT',    '');

UPDATE sys_api SET title = '员工列表' WHERE id = 9046;
UPDATE sys_api SET title = '员工详情' WHERE id = 9047;
UPDATE sys_api SET title = '员工新增' WHERE id = 9048;
UPDATE sys_api SET title = '员工修改' WHERE id = 9049;
UPDATE sys_api SET title = '员工删除' WHERE id = 9050;

-- ---------------------------------------------------------------- 4. 独立菜单「站点员工」
-- 挂在根级（parent_id=0），面包屑为 首页 > 站点员工，与参考界面一致。
INSERT IGNORE INTO sys_menu
(menu_id, menu_name, title, icon, path, paths, menu_type, action, permission, parent_id,
 no_cache, breadcrumb, component, sort, visible, is_frame, create_by, update_by, created_at, updated_at, app_code)
VALUES
(9040, 'BizStaff', '站点员工', 'user', '/biz/staff', '/0/9040', 'C', '无', 'admin:bizStaff:list', 0,
 false, '', '/biz/staff/index', 50, '0', '1', 0, 1, NOW(3), NOW(3), ''),
(9041, 'BizStaffAdd', '员工新增', 'app-group-fill', '', '/0/9040/9041', 'F', 'POST', 'admin:bizStaff:add', 9040,
 false, '', '', 10, '0', '1', 0, 1, NOW(3), NOW(3), ''),
(9042, 'BizStaffRemove', '员工删除', 'app-group-fill', '', '/0/9040/9042', 'F', 'DELETE', 'admin:bizStaff:remove', 9040,
 false, '', '', 20, '0', '1', 0, 1, NOW(3), NOW(3), '');

-- ---------------------------------------------------------------- 5. 移除站点设置下的旧司机按钮
-- 司机维护改为独立页面后，站点设置里不再有司机 tab，这两个按钮一并撤掉。
DELETE FROM sys_menu_api_rule WHERE sys_menu_menu_id IN (9038, 9039);
DELETE FROM sys_role_menu WHERE menu_id IN (9038, 9039);
DELETE FROM sys_menu WHERE menu_id IN (9038, 9039);

-- ---------------------------------------------------------------- 6. 菜单与接口关联
INSERT IGNORE INTO sys_menu_api_rule (sys_menu_menu_id, sys_api_id) VALUES
(9040, 9046), (9040, 9047), (9040, 9048), (9040, 9049), (9040, 9050), (9040, 9052), (9040, 9053),
(9041, 9048), (9041, 9049),
(9042, 9052);

-- ---------------------------------------------------------------- 7. 管理员角色绑定
INSERT IGNORE INTO sys_role_menu (role_id, menu_id) VALUES
(1, 9040), (1, 9041), (1, 9042);
