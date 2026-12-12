-- 新增「站点管理员」角色：默认拥有全部站点的最高业务权限。
--
-- 与「回收站长」(station_chief) 的区别只有两点：
--   1. 站点范围是全部 —— 不依赖 biz_staff_station 绑定，新增站点自动纳入；
--   2. 权限范围多出站点维护与商品（品类/服务类型）维护。
-- 与「系统管理员」(admin) 的区别：站点管理员只能进业务菜单，
-- 碰不到系统设置、角色权限、操作日志。

SET NAMES utf8mb4;

-- ── 1. 角色 ───────────────────────────────────────────────
INSERT INTO sys_role
  (role_id, role_name, status, role_key, role_sort, flag, remark, admin, data_scope, created_at, updated_at, deleted_at)
VALUES
  (4, '站点管理员', '2', 'station_admin', 3, '',
   '管理全部站点的作业单、追溯、统计、员工与站点配置；只进业务菜单，不参与小程序打卡',
   0, '1', NOW(3), NOW(3), 0);

-- ── 2. 接口权限：先复制站长的 21 条，再补站点/商品维护 ──────
INSERT INTO casbin_rule (ptype, v0, v1, v2)
SELECT ptype, 'station_admin', v1, v2 FROM casbin_rule WHERE v0 = 'station_chief';

INSERT INTO casbin_rule (ptype, v0, v1, v2) VALUES
  ('p', 'station_admin', '/api/v1/biz-order', 'DELETE'),

  ('p', 'station_admin', '/api/v1/biz-community/:id', 'GET'),
  ('p', 'station_admin', '/api/v1/biz-community', 'POST'),
  ('p', 'station_admin', '/api/v1/biz-community/:id', 'PUT'),
  ('p', 'station_admin', '/api/v1/biz-community', 'DELETE'),
  ('p', 'station_admin', '/api/v1/biz-community/nearby', 'GET'),
  ('p', 'station_admin', '/api/v1/biz-community/geo-config', 'GET'),
  ('p', 'station_admin', '/api/v1/biz-community/geo-search', 'GET'),
  ('p', 'station_admin', '/api/v1/biz-community/geo-reverse', 'GET'),

  ('p', 'station_admin', '/api/v1/biz-goods-category', 'POST'),
  ('p', 'station_admin', '/api/v1/biz-goods-category/:id', 'PUT'),
  ('p', 'station_admin', '/api/v1/biz-goods-category', 'DELETE'),

  ('p', 'station_admin', '/api/v1/biz-goods-service-type', 'GET'),
  ('p', 'station_admin', '/api/v1/biz-goods-service-type', 'POST'),
  ('p', 'station_admin', '/api/v1/biz-goods-service-type/:id', 'PUT'),
  ('p', 'station_admin', '/api/v1/biz-goods-service-type/:id', 'DELETE');

-- ── 3. 菜单：业务四块 + 站点设置 + 品类设置 ────────────────
INSERT INTO sys_role_menu (role_id, menu_id) VALUES
  (4, 9029),  -- Biz 目录
  (4, 9030),  -- 订单台账
  (4, 9033),  -- 订单查询
  (4, 9034),  -- 订单新增
  (4, 9046),  -- 订单编辑
  (4, 9031),  -- 作业回溯
  (4, 9032),  -- 统计
  (4, 9040),  -- 员工管理
  (4, 9041),  -- 员工新增
  (4, 9042),  -- 员工删除
  (4, 9047),  -- 员工审核
  (4, 9035),  -- 业务设置（小区/站点）
  (4, 9036),  -- 站点新增
  (4, 9037),  -- 站点删除
  (4, 9043),  -- 品类管理
  (4, 9044),  -- 品类新增
  (4, 9045);  -- 品类删除
