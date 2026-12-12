-- 站点管理（截图字段 + 区域字典）迁移 · 2026-11-30
-- 幂等：列用存储过程逐列判存在，表用 IF NOT EXISTS，数据用 INSERT IGNORE。
-- 执行方式：mysql -h127.0.0.1 -P33068 -u<user> -p<pwd> goadmin < migration_station.sql

-- ---------------------------------------------------------------- 1. 站点表扩列
DROP PROCEDURE IF EXISTS wb_add_station_columns;
DELIMITER //
CREATE PROCEDURE wb_add_station_columns()
BEGIN
  IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'biz_community' AND column_name = 'type') THEN
    ALTER TABLE biz_community ADD COLUMN type tinyint NOT NULL DEFAULT 3 COMMENT '1流动回收站 2分拣站 3回收站' AFTER name;
  END IF;
  IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'biz_community' AND column_name = 'code') THEN
    ALTER TABLE biz_community ADD COLUMN code varchar(64) DEFAULT NULL COMMENT '站点编号' AFTER type;
  END IF;
  IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'biz_community' AND column_name = 'points') THEN
    ALTER TABLE biz_community ADD COLUMN points int NOT NULL DEFAULT 0 COMMENT '积分' AFTER code;
  END IF;
  IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'biz_community' AND column_name = 'province_id') THEN
    ALTER TABLE biz_community ADD COLUMN province_id varchar(32) DEFAULT NULL COMMENT '省份ID' AFTER points;
  END IF;
  IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'biz_community' AND column_name = 'city_id') THEN
    ALTER TABLE biz_community ADD COLUMN city_id varchar(32) DEFAULT NULL COMMENT '城市ID' AFTER province_id;
  END IF;
  IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'biz_community' AND column_name = 'county_id') THEN
    ALTER TABLE biz_community ADD COLUMN county_id varchar(32) DEFAULT NULL COMMENT '区县ID' AFTER city_id;
  END IF;
  IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'biz_community' AND column_name = 'town_id') THEN
    ALTER TABLE biz_community ADD COLUMN town_id varchar(32) DEFAULT NULL COMMENT '乡镇ID' AFTER county_id;
  END IF;
  IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'biz_community' AND column_name = 'province_name') THEN
    ALTER TABLE biz_community ADD COLUMN province_name varchar(128) DEFAULT NULL COMMENT '省份名' AFTER town_id;
  END IF;
  IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'biz_community' AND column_name = 'city_name') THEN
    ALTER TABLE biz_community ADD COLUMN city_name varchar(128) DEFAULT NULL COMMENT '城市名' AFTER province_name;
  END IF;
  IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'biz_community' AND column_name = 'county_name') THEN
    ALTER TABLE biz_community ADD COLUMN county_name varchar(128) DEFAULT NULL COMMENT '区县名' AFTER city_name;
  END IF;
  IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'biz_community' AND column_name = 'town_name') THEN
    ALTER TABLE biz_community ADD COLUMN town_name varchar(128) DEFAULT NULL COMMENT '乡镇名' AFTER county_name;
  END IF;
  IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'biz_community' AND column_name = 'region') THEN
    ALTER TABLE biz_community ADD COLUMN region varchar(512) DEFAULT NULL COMMENT '区域全称' AFTER town_name;
  END IF;
END//
DELIMITER ;
CALL wb_add_station_columns();
DROP PROCEDURE IF EXISTS wb_add_station_columns;

-- ------------------------------------------------- 1b. type 列口径对齐官方文档
-- 枚举由「1回收站 2流动回收站 3分拣站」改为「1流动回收站 2分拣站 3回收站」
-- （官方文档分拣站列表 / 小区列表 / 根据经纬度获取分拣站 三处均为 {2:分拣站;3:回收站}）。
-- 站点表当前无数据，因此不需要做数值搬迁，只改列注释与默认值。
-- MODIFY 会重写整列定义，字段类型/长度/顺序与上面 ADD 保持一致。
ALTER TABLE biz_community
  MODIFY COLUMN type tinyint NOT NULL DEFAULT 3 COMMENT '1流动回收站 2分拣站 3回收站';

-- ---------------------------------------------------------------- 2. 区域字典
CREATE TABLE IF NOT EXISTS biz_region (
  id            bigint       NOT NULL AUTO_INCREMENT COMMENT '主键',
  parent_id     bigint       NOT NULL DEFAULT 0 COMMENT '父级ID；省级为0',
  level         tinyint      NOT NULL COMMENT '1省 2市 3区县 4乡镇',
  name          varchar(128) NOT NULL COMMENT '区域名称',
  sort          int          NOT NULL DEFAULT 0 COMMENT '同级排序',
  status        tinyint      NOT NULL DEFAULT 1 COMMENT '1启用 0停用',
  create_by     bigint                DEFAULT NULL,
  update_by     bigint                DEFAULT NULL,
  created_at    datetime(3)           DEFAULT CURRENT_TIMESTAMP(3),
  updated_at    datetime(3)           DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at    bigint       NOT NULL DEFAULT 0 COMMENT '软删标记',
  PRIMARY KEY (id),
  KEY idx_parent_level (parent_id, level, status, deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='省市区县乡镇区域字典';

-- 示例种子：上海/奉贤（对应截图）+ 浙江/杭州，便于调试四级联动；后续手工扩充。
INSERT IGNORE INTO biz_region (id, parent_id, level, name, sort, status, create_by, update_by) VALUES
(1, 0, 1, '上海市', 1, 1, 0, 1),
(2, 1, 2, '市辖区', 1, 1, 0, 1),
(3, 2, 3, '奉贤区', 1, 1, 0, 1),
(4, 3, 4, '奉城镇', 1, 1, 0, 1),
(5, 0, 1, '浙江省', 2, 1, 0, 1),
(6, 5, 2, '杭州市', 1, 1, 0, 1),
(7, 6, 3, '西湖区', 1, 1, 0, 1),
(8, 7, 4, '文新街道', 1, 1, 0, 1);

-- ---------------------------------------------------------------- 3. 接口登记
INSERT IGNORE INTO sys_api (id, handle, title, path, type, action, app_code) VALUES
(9051, 'go-admin/app/biz/apis.AdminRegionApi.Options', '区域下拉', '/api/v1/biz-region/options', 'SYS', 'GET', '');

INSERT IGNORE INTO sys_menu_api_rule (sys_menu_menu_id, sys_api_id) VALUES (9035, 9051);

-- 菜单按钮文案随「小区维护」改为「站点新增/删除」对齐。
UPDATE sys_menu SET title = '站点新增' WHERE menu_id = 9036;
UPDATE sys_menu SET title = '站点删除' WHERE menu_id = 9037;

-- ---------------------------------------------------------------- 4. 附近站点接口
-- 按经纬度查附近站点，对齐官方接口文档 /address/get_station_by_latlng：
-- 入参 latitude/longitude/distance（String，distance 默认 5000 米），
-- 出参 id/name/type/distance 均为字符串。
-- 后台侧 GET /api/v1/biz-community/nearby 走 Casbin，需要登记 sys_api 并挂到「站点设置」菜单。
INSERT IGNORE INTO sys_api (id, handle, title, path, type, action, app_code) VALUES
(9054, 'go-admin/app/biz/apis.AdminCommunityApi.Nearby', '附近站点', '/api/v1/biz-community/nearby', 'SYS', 'GET', '');

INSERT IGNORE INTO sys_menu_api_rule (sys_menu_menu_id, sys_api_id) VALUES (9035, 9054);

-- ---------------------------------------------------------------- 5. 打卡记录落库选中站点
-- 司机端打卡时按定位选中的附近站点记到点位记录上，站点名由后端按 id 回查写入。
DROP PROCEDURE IF EXISTS wb_add_load_record_station_columns;
DELIMITER //
CREATE PROCEDURE wb_add_load_record_station_columns()
BEGIN
  IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'biz_order_load_record' AND column_name = 'station_id') THEN
    ALTER TABLE biz_order_load_record ADD COLUMN station_id bigint DEFAULT NULL COMMENT '打卡选中的站点ID biz_community.id' AFTER remark;
  END IF;
  IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = DATABASE() AND table_name = 'biz_order_load_record' AND column_name = 'station_name') THEN
    ALTER TABLE biz_order_load_record ADD COLUMN station_name varchar(128) DEFAULT NULL COMMENT '打卡选中的站点名（后端按 id 回查）' AFTER station_id;
  END IF;
END//
DELIMITER ;
CALL wb_add_load_record_station_columns();
DROP PROCEDURE IF EXISTS wb_add_load_record_station_columns;
