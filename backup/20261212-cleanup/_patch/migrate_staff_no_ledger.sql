-- 员工编号台账：编号一经发出永久占用，改号后旧号留档不再复用
CREATE TABLE IF NOT EXISTS `biz_staff_no_ledger` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '主键',
  `staff_no` varchar(16) NOT NULL COMMENT '发放过的员工编号',
  `user_id` bigint NOT NULL DEFAULT '0' COMMENT '发放对象 sys_user.user_id；0 表示已占位未绑定',
  `action` varchar(16) NOT NULL DEFAULT 'assign' COMMENT 'assign 建号发放 change 改号发放',
  `create_by` bigint DEFAULT NULL,
  `update_by` bigint DEFAULT NULL,
  `created_at` datetime(3) DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` datetime(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  `deleted_at` bigint NOT NULL DEFAULT '0' COMMENT '软删标记',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_staff_no_ledger` (`staff_no`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='员工编号发放台账：发出的编号永久占用';

-- 回填存量编号（含软删账号：发出去过就算占用）
INSERT IGNORE INTO `biz_staff_no_ledger` (`staff_no`, `user_id`, `action`, `created_at`, `updated_at`)
SELECT `staff_no`, `user_id`, 'assign', NOW(3), NOW(3)
FROM `sys_user`
WHERE `staff_no` IS NOT NULL AND `staff_no` <> '';

-- YG002 属于今晚删掉的微信测试账号，按「发出过即占用」规则补登记
INSERT IGNORE INTO `biz_staff_no_ledger` (`staff_no`, `user_id`, `action`, `created_at`, `updated_at`)
VALUES ('YG002', 0, 'assign', NOW(3), NOW(3));

-- 账号与编号合并：driver01 的登录账号统一为 YG001
UPDATE `sys_user` SET `username` = 'YG001' WHERE `user_id` = 2 AND `username` = 'driver01';
