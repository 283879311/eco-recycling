import re
import pathlib

p = pathlib.Path("config/db.sql")
s = p.read_text(encoding="utf-8")

COLS = (
    "(menu_id, menu_name, title, icon, path, paths, menu_type, action, permission, parent_id, "
    "no_cache, breadcrumb, component, sort, visible, is_frame, create_by, update_by, created_at, updated_at)"
)


def fix(m):
    body = m.group(1)
    body = re.sub(r",\s*NULL\);\s*$", ");", body)
    return "INSERT INTO sys_menu " + COLS + " VALUES (" + body + ";"


# sys_menu 现在有 23 列（含 app_code / seed_code），旧写法只有 21 个值，
# 照原样重建库会 Column count doesn't match。
s, n = re.subn(r"INSERT INTO sys_menu VALUES \((.*?)\);", fix, s)
print("修正无列名 INSERT:", n)

SETTING_SQL = """
-- ============================================================
-- 站点设置（小区档案 + 司机维护）
-- 司机不另建表：就是 sys_user 中 role_id 指向 role_key='driver' 的账号。
-- ============================================================
CREATE TABLE IF NOT EXISTS biz_community (
  id            bigint       NOT NULL AUTO_INCREMENT COMMENT '主键',
  name          varchar(128) NOT NULL COMMENT '小区/站点名称',
  district      varchar(128)          DEFAULT NULL COMMENT '区县',
  address       varchar(512)          DEFAULT NULL COMMENT '详细地址',
  lng           decimal(10,7)         DEFAULT NULL COMMENT '经度 GCJ-02',
  lat           decimal(10,7)         DEFAULT NULL COMMENT '纬度 GCJ-02',
  contact_name  varchar(64)           DEFAULT NULL COMMENT '联系人',
  contact_phone varchar(32)           DEFAULT NULL COMMENT '联系电话',
  status        tinyint      NOT NULL DEFAULT 1 COMMENT '1启用 0停用',
  remark        varchar(500)          DEFAULT NULL COMMENT '备注',
  create_by     bigint                DEFAULT NULL,
  update_by     bigint                DEFAULT NULL,
  created_at    datetime(3)           DEFAULT CURRENT_TIMESTAMP(3),
  updated_at    datetime(3)           DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at    bigint       NOT NULL DEFAULT 0 COMMENT '软删标记（go-admin 约定）',
  PRIMARY KEY (id),
  UNIQUE KEY uk_name_district (name, district, deleted_at),
  KEY idx_status (status, deleted_at),
  KEY idx_district (district, deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='小区/站点档案';

INSERT IGNORE INTO sys_api (id, handle, title, path, type, action, app_code) VALUES
(9040, 'go-admin/common/actions.Index[BizCommunity]',   '小区列表',   '/api/v1/biz-community',         'SYS', 'GET',    ''),
(9041, 'go-admin/common/actions.View[BizCommunity]',    '小区详情',   '/api/v1/biz-community/:id',     'SYS', 'GET',    ''),
(9042, 'go-admin/common/actions.Create[BizCommunity]',  '小区新增',   '/api/v1/biz-community',         'SYS', 'POST',   ''),
(9043, 'go-admin/common/actions.Update[BizCommunity]',  '小区修改',   '/api/v1/biz-community/:id',     'SYS', 'PUT',    ''),
(9044, 'go-admin/common/actions.Delete[BizCommunity]',  '小区删除',   '/api/v1/biz-community',         'SYS', 'DELETE', ''),
(9045, 'go-admin/app/biz/apis.AdminCommunityApi.Options', '小区下拉', '/api/v1/biz-community/options', 'SYS', 'GET',    ''),
(9046, 'go-admin/app/biz/apis.AdminStaffApi.GetPage',   '司机列表',   '/api/v1/biz-staff',             'SYS', 'GET',    ''),
(9047, 'go-admin/app/biz/apis.AdminStaffApi.Get',       '司机详情',   '/api/v1/biz-staff/:id',         'SYS', 'GET',    ''),
(9048, 'go-admin/app/biz/apis.AdminStaffApi.Insert',    '司机新增',   '/api/v1/biz-staff',             'SYS', 'POST',   ''),
(9049, 'go-admin/app/biz/apis.AdminStaffApi.Update',    '司机修改',   '/api/v1/biz-staff/:id',         'SYS', 'PUT',    ''),
(9050, 'go-admin/app/biz/apis.AdminStaffApi.Remove',    '司机删除',   '/api/v1/biz-staff/:id',         'SYS', 'DELETE', '');

INSERT IGNORE INTO sys_menu {cols} VALUES
(9035, 'BizSetting', '站点设置', 'setting', '/biz/setting', '/9029/9035', 'C', '无', 'admin:bizSetting:list', 9029, false, '', '/biz/setting/index', 40, '0', '1', 0, 1, NOW(3), NOW(3)),
(9036, 'BizCommunityAdd', '小区维护', 'app-group-fill', '', '/9029/9035/9036', 'F', 'POST', 'admin:bizCommunity:add', 9035, false, '', '', 10, '0', '1', 0, 1, NOW(3), NOW(3)),
(9037, 'BizCommunityRemove', '小区删除', 'app-group-fill', '', '/9029/9035/9037', 'F', 'DELETE', 'admin:bizCommunity:remove', 9035, false, '', '', 20, '0', '1', 0, 1, NOW(3), NOW(3)),
(9038, 'BizStaffAdd', '司机维护', 'app-group-fill', '', '/9029/9035/9038', 'F', 'POST', 'admin:bizStaff:add', 9035, false, '', '', 30, '0', '1', 0, 1, NOW(3), NOW(3)),
(9039, 'BizStaffRemove', '司机删除', 'app-group-fill', '', '/9029/9035/9039', 'F', 'DELETE', 'admin:bizStaff:remove', 9035, false, '', '', 40, '0', '1', 0, 1, NOW(3), NOW(3));

INSERT IGNORE INTO sys_menu_api_rule (sys_menu_menu_id, sys_api_id) VALUES
(9035, 9040), (9035, 9041), (9035, 9042), (9035, 9043), (9035, 9044), (9035, 9045),
(9035, 9046), (9035, 9047), (9035, 9048), (9035, 9049), (9035, 9050),
(9036, 9042), (9036, 9043),
(9037, 9044),
(9038, 9048), (9038, 9049),
(9039, 9050);

INSERT IGNORE INTO sys_role_menu (role_id, menu_id) VALUES
(1, 9035), (1, 9036), (1, 9037), (1, 9038), (1, 9039);
""".replace("{cols}", COLS)

p.write_text(s.rstrip() + "\n" + SETTING_SQL, encoding="utf-8")
print("db.sql 行数:", len(p.read_text(encoding="utf-8").splitlines()))
