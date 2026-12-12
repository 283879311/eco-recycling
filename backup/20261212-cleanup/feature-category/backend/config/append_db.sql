
-- ---------------------------------------------------------------- 货物分类设置（2026-11-30 追加）
-- 分类树字段对齐官方接口文档 /category/lists：pid / lev / name / image / jifen / price /
-- type（计算方式）/ is_modify（是否允许修改）。
-- 服务类型不是写死的枚举，运营自己增删改，所以单独一张表，分类行引用它的 id。
CREATE TABLE IF NOT EXISTS biz_goods_service_type (
  id         bigint      NOT NULL AUTO_INCREMENT COMMENT '主键',
  name       varchar(64) NOT NULL COMMENT '服务类型名称',
  sort       int         NOT NULL DEFAULT 0 COMMENT '排序',
  status     tinyint     NOT NULL DEFAULT 1 COMMENT '1启用 0停用',
  create_by  bigint               DEFAULT NULL,
  update_by  bigint               DEFAULT NULL,
  created_at datetime(3)          DEFAULT CURRENT_TIMESTAMP(3),
  updated_at datetime(3)          DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at bigint      NOT NULL DEFAULT 0 COMMENT '软删标记（go-admin 约定）',
  PRIMARY KEY (id),
  KEY idx_status (status, deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='货物分类-服务类型';

CREATE TABLE IF NOT EXISTS biz_goods_category (
  id              bigint       NOT NULL AUTO_INCREMENT COMMENT '主键',
  pid             bigint       NOT NULL DEFAULT 0 COMMENT '父分类ID，0为顶级',
  lev             tinyint      NOT NULL DEFAULT 1 COMMENT '层级，顶级为1，最多三级',
  name            varchar(128) NOT NULL COMMENT '分类名',
  image           varchar(512)          DEFAULT NULL COMMENT '分类图URL',
  service_type_id bigint                DEFAULT NULL COMMENT '服务类型ID biz_goods_service_type.id',
  type            tinyint      NOT NULL DEFAULT 3 COMMENT '计算方式 1积分/kg 2积分/次 3金额/kg 4金额/次',
  jifen           decimal(12,2) NOT NULL DEFAULT 0.00 COMMENT '积分',
  price           decimal(12,2) NOT NULL DEFAULT 0.00 COMMENT '价格',
  is_modify       tinyint      NOT NULL DEFAULT 1 COMMENT '是否允许修改价格或积分 1允许 2不许',
  status          tinyint      NOT NULL DEFAULT 1 COMMENT '1启用 0停用',
  sort            int          NOT NULL DEFAULT 0 COMMENT '排序',
  remark          varchar(500)          DEFAULT NULL COMMENT '备注',
  create_by       bigint                DEFAULT NULL,
  update_by       bigint                DEFAULT NULL,
  created_at      datetime(3)           DEFAULT CURRENT_TIMESTAMP(3),
  updated_at      datetime(3)           DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at      bigint       NOT NULL DEFAULT 0 COMMENT '软删标记（go-admin 约定）',
  PRIMARY KEY (id),
  KEY idx_pid (pid, deleted_at),
  KEY idx_service_type_id (service_type_id, deleted_at),
  KEY idx_name (name, deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='货物分类树';

-- 接口登记：分类树与服务类型
INSERT IGNORE INTO sys_api (id, handle, title, path, type, action, app_code) VALUES
(9055, 'go-admin/app/biz/apis.AdminGoodsCategoryApi.Tree',             '货物分类树',   '/api/v1/biz-goods-category/tree',        'SYS', 'GET',    ''),
(9056, 'go-admin/app/biz/apis.AdminGoodsCategoryApi.Insert',          '货物分类新增', '/api/v1/biz-goods-category',              'SYS', 'POST',   ''),
(9057, 'go-admin/app/biz/apis.AdminGoodsCategoryApi.Update',          '货物分类修改', '/api/v1/biz-goods-category/:id',          'SYS', 'PUT',    ''),
(9058, 'go-admin/app/biz/apis.AdminGoodsCategoryApi.Remove',          '货物分类删除', '/api/v1/biz-goods-category',              'SYS', 'DELETE', ''),
(9059, 'go-admin/app/biz/apis.AdminGoodsCategoryApi.ServiceTypeList',  '服务类型列表', '/api/v1/biz-goods-service-type',          'SYS', 'GET',    ''),
(9060, 'go-admin/app/biz/apis.AdminGoodsCategoryApi.ServiceTypeInsert','服务类型新增', '/api/v1/biz-goods-service-type',          'SYS', 'POST',   ''),
(9061, 'go-admin/app/biz/apis.AdminGoodsCategoryApi.ServiceTypeUpdate','服务类型修改', '/api/v1/biz-goods-service-type/:id',      'SYS', 'PUT',    ''),
(9062, 'go-admin/app/biz/apis.AdminGoodsCategoryApi.ServiceTypeRemove','服务类型删除', '/api/v1/biz-goods-service-type/:id',      'SYS', 'DELETE', '');

-- 菜单：「分类设置」挂在 Biz 下，与站点设置、作业单台账平级
INSERT IGNORE INTO sys_menu
(menu_id, menu_name, title, icon, path, paths, menu_type, action, permission, parent_id,
 no_cache, breadcrumb, component, sort, visible, is_frame, create_by, update_by, created_at, updated_at, app_code)
VALUES
(9043, 'BizCategoryManage', '分类设置', 'tree-table', '/biz/category', '/9029/9043', 'C', '无', 'admin:bizGoodsCategory:list', 9029,
 false, '', '/biz/category/index', 50, '0', '1', 0, 1, NOW(3), NOW(3), ''),
(9044, 'BizGoodsCategoryAdd', '分类新增', 'app-group-fill', '', '/9029/9043/9044', 'F', 'POST', 'admin:bizGoodsCategory:add', 9043,
 false, '', '', 10, '0', '1', 0, 1, NOW(3), NOW(3), ''),
(9045, 'BizGoodsCategoryRemove', '分类删除', 'app-group-fill', '', '/9029/9043/9045', 'F', 'DELETE', 'admin:bizGoodsCategory:remove', 9043,
 false, '', '', 20, '0', '1', 0, 1, NOW(3), NOW(3), '');

INSERT IGNORE INTO sys_menu_api_rule (sys_menu_menu_id, sys_api_id) VALUES
(9043, 9055), (9043, 9056), (9043, 9057), (9043, 9058),
(9043, 9059), (9043, 9060), (9043, 9061), (9043, 9062),
(9044, 9056),
(9045, 9058);

INSERT IGNORE INTO sys_role_menu (role_id, menu_id) VALUES
(1, 9043), (1, 9044), (1, 9045);
