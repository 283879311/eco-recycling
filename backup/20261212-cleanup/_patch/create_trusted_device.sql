-- 后台登录信任设备（免验证码）
-- 2026-12-03
CREATE TABLE IF NOT EXISTS `sys_trusted_device` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '主键',
  `user_id` bigint NOT NULL COMMENT 'sys_user.user_id',
  `token_hash` char(64) NOT NULL COMMENT 'sha256(明文令牌)，明文只在签发时下发一次',
  `user_agent` varchar(255) DEFAULT NULL COMMENT '签发时的浏览器 UA，便于用户辨认',
  `ip` varchar(64) DEFAULT NULL COMMENT '签发时的客户端 IP',
  `last_used_at` datetime(3) DEFAULT NULL COMMENT '最近一次用它免验证码登录的时间',
  `expires_at` datetime(3) NOT NULL COMMENT '过期时间，每次使用滑动续期',
  `create_by` bigint DEFAULT NULL,
  `update_by` bigint DEFAULT NULL,
  `created_at` datetime(3) DEFAULT CURRENT_TIMESTAMP(3),
  `updated_at` datetime(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  `deleted_at` bigint NOT NULL DEFAULT 0 COMMENT '软删标记（go-admin 约定）',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_token_hash` (`token_hash`),
  KEY `idx_user` (`user_id`,`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMMENT='后台登录信任设备（免验证码）';
