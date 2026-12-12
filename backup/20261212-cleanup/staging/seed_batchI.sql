-- 批次 I 测试数据：1 个站点（奉贤区奉城镇）+ 1 张作业单（driver01）+ 2 条打卡记录（1 带站点 / 1 不带）
INSERT INTO biz_community (id, name, type, province_id, city_id, county_id, town_id, province_name, city_name, county_name, town_name, region, address, lng, lat, status, create_by, created_at, updated_at, deleted_at)
VALUES (9001, 'WB测试-回收站奉城', 3, '1', '2', '3', '4', '上海市', '市辖区', '奉贤区', '奉城镇', '上海市市辖区奉贤区奉城镇', '奉城镇测试路1号', 121.6432000, 30.9135000, 1, 1, NOW(3), NOW(3), 0);

INSERT INTO biz_order (id, order_no, driver_id, status, source, plan_address, created_at, updated_at, deleted_at, create_by)
VALUES (9001, 'WB-TEST-ORDER-9001', 2, 20, 1, '上海市奉贤区奉城镇测试地址101', NOW(3), NOW(3), 0, 1);

INSERT INTO biz_order_load_record (id, order_id, point_seq, lng, lat, address, district, station_id, data_source, created_at, updated_at, deleted_at)
VALUES (9001, 9001, 1, 121.6500000, 30.9200000, '上海市奉贤区奉城镇 WB打卡点1', '奉贤区', 9001, 2, NOW(3), NOW(3), 0),
       (9002, 9001, 2, 121.6600000, 30.9300000, '上海市奉贤区奉城镇 WB打卡点2', '奉贤区', NULL, 2, NOW(3), NOW(3), 0);

SELECT 'seed done' AS done;
