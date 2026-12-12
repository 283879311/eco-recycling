-- 批次1：订单区域归属 + 员工服务区域表
-- 可重复执行（列/索引先查 information_schema）

-- 1) 订单加区域字段
SET @db := DATABASE();

SET @s := (SELECT IF(COUNT(*)=0,
  'ALTER TABLE biz_order ADD COLUMN province_id varchar(32) NULL COMMENT ''省份ID biz_region.id''',
  'DO 0') FROM information_schema.COLUMNS
  WHERE TABLE_SCHEMA=@db AND TABLE_NAME='biz_order' AND COLUMN_NAME='province_id');
PREPARE st FROM @s; EXECUTE st; DEALLOCATE PREPARE st;

SET @s := (SELECT IF(COUNT(*)=0,
  'ALTER TABLE biz_order ADD COLUMN city_id varchar(32) NULL COMMENT ''城市ID biz_region.id''',
  'DO 0') FROM information_schema.COLUMNS
  WHERE TABLE_SCHEMA=@db AND TABLE_NAME='biz_order' AND COLUMN_NAME='city_id');
PREPARE st FROM @s; EXECUTE st; DEALLOCATE PREPARE st;

SET @s := (SELECT IF(COUNT(*)=0,
  'ALTER TABLE biz_order ADD COLUMN county_id varchar(32) NULL COMMENT ''区县ID biz_region.id''',
  'DO 0') FROM information_schema.COLUMNS
  WHERE TABLE_SCHEMA=@db AND TABLE_NAME='biz_order' AND COLUMN_NAME='county_id');
PREPARE st FROM @s; EXECUTE st; DEALLOCATE PREPARE st;

SET @s := (SELECT IF(COUNT(*)=0,
  'ALTER TABLE biz_order ADD COLUMN town_id varchar(32) NULL COMMENT ''乡镇ID biz_region.id''',
  'DO 0') FROM information_schema.COLUMNS
  WHERE TABLE_SCHEMA=@db AND TABLE_NAME='biz_order' AND COLUMN_NAME='town_id');
PREPARE st FROM @s; EXECUTE st; DEALLOCATE PREPARE st;

SET @s := (SELECT IF(COUNT(*)=0,
  'ALTER TABLE biz_order ADD COLUMN region_name varchar(256) NULL COMMENT ''区域全称（省市区乡）冗余''',
  'DO 0') FROM information_schema.COLUMNS
  WHERE TABLE_SCHEMA=@db AND TABLE_NAME='biz_order' AND COLUMN_NAME='region_name');
PREPARE st FROM @s; EXECUTE st; DEALLOCATE PREPARE st;

SET @s := (SELECT IF(COUNT(*)=0,
  'ALTER TABLE biz_order ADD KEY idx_region (county_id, town_id)',
  'DO 0') FROM information_schema.STATISTICS
  WHERE TABLE_SCHEMA=@db AND TABLE_NAME='biz_order' AND INDEX_NAME='idx_region');
PREPARE st FROM @s; EXECUTE st; DEALLOCATE PREPARE st;

-- 2) 员工服务区域表
CREATE TABLE IF NOT EXISTS `biz_staff_region` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '主键',
  `user_id` bigint NOT NULL COMMENT 'sys_user.user_id',
  `region_id` bigint NOT NULL COMMENT 'biz_region.id',
  `region_level` tinyint NOT NULL COMMENT '3区县 4乡镇（不允许1/2）',
  `region_name` varchar(128) DEFAULT NULL COMMENT '区域名（冗余，展示用）',
  `status` tinyint NOT NULL DEFAULT '1' COMMENT '1启用 0停用',
  `create_by` bigint DEFAULT NULL,
  `update_by` bigint DEFAULT NULL,
  `created_at` datetime(3) DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` datetime(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  `deleted_at` bigint NOT NULL DEFAULT '0' COMMENT '软删标记（go-admin 约定）',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_user_region` (`user_id`,`region_id`,`deleted_at`),
  KEY `idx_region` (`region_id`,`region_level`,`deleted_at`),
  KEY `idx_user` (`user_id`,`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='员工服务区域（区县/乡镇）';

-- 3) 站点按区域反查的索引
SET @s := (SELECT IF(COUNT(*)=0,
  'ALTER TABLE biz_community ADD KEY idx_county (county_id, status, deleted_at)',
  'DO 0') FROM information_schema.STATISTICS
  WHERE TABLE_SCHEMA=@db AND TABLE_NAME='biz_community' AND INDEX_NAME='idx_county');
PREPARE st FROM @s; EXECUTE st; DEALLOCATE PREPARE st;

SET @s := (SELECT IF(COUNT(*)=0,
  'ALTER TABLE biz_community ADD KEY idx_town (town_id, status, deleted_at)',
  'DO 0') FROM information_schema.STATISTICS
  WHERE TABLE_SCHEMA=@db AND TABLE_NAME='biz_community' AND INDEX_NAME='idx_town');
PREPARE st FROM @s; EXECUTE st; DEALLOCATE PREPARE st;

-- 4) 存量回填 A：优先取该单第一个打卡站点（point_seq 最小）的区域
UPDATE biz_order o
JOIN (
  SELECT l.order_id,
         CAST(SUBSTRING_INDEX(GROUP_CONCAT(l.station_id ORDER BY l.point_seq, l.id), ',', 1) AS UNSIGNED) AS station_id
  FROM biz_order_load_record l
  WHERE l.deleted_at=0 AND l.station_id IS NOT NULL
  GROUP BY l.order_id
) t ON t.order_id = o.id
JOIN biz_community c ON c.id = t.station_id
SET o.province_id = c.province_id,
    o.city_id     = c.city_id,
    o.county_id   = c.county_id,
    o.town_id     = c.town_id,
    o.region_name = COALESCE(NULLIF(TRIM(CONCAT(IFNULL(c.province_name,''), IFNULL(c.city_name,''), IFNULL(c.county_name,''), IFNULL(c.town_name,''))), ''), c.region)
WHERE o.deleted_at=0
  AND o.county_id IS NULL
  AND c.county_id IS NOT NULL;

-- 5) 存量回填 B：没有打卡站点，回退到司机直绑站点（取 station_id 最小的启用站点）
UPDATE biz_order o
JOIN (
  SELECT ss.user_id, MIN(ss.station_id) AS station_id
  FROM biz_staff_station ss
  WHERE ss.deleted_at=0 AND ss.status=1
  GROUP BY ss.user_id
) t ON t.user_id = o.driver_id
JOIN biz_community c ON c.id = t.station_id
SET o.province_id = c.province_id,
    o.city_id     = c.city_id,
    o.county_id   = c.county_id,
    o.town_id     = c.town_id,
    o.region_name = COALESCE(NULLIF(TRIM(CONCAT(IFNULL(c.province_name,''), IFNULL(c.city_name,''), IFNULL(c.county_name,''), IFNULL(c.town_name,''))), ''), c.region)
WHERE o.deleted_at=0
  AND o.county_id IS NULL
  AND c.county_id IS NOT NULL;

-- 6) 校验输出
SELECT id, order_no, driver_id, province_id, city_id, county_id, town_id, region_name
FROM biz_order WHERE deleted_at=0 ORDER BY id;

SELECT COUNT(*) AS total_orders,
       SUM(county_id IS NOT NULL AND county_id<>'') AS has_county,
       SUM(town_id   IS NOT NULL AND town_id<>'')   AS has_town
FROM biz_order WHERE deleted_at=0;
