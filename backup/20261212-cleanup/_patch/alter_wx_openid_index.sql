-- 微信账号「删了就不能再注册」的解禁（2026-12-03 批次 A）
--
-- 原索引是 wx_openid 单列，软删除的账号仍然占着这个 openid。于是删除之后
-- 同一个微信再登录必然撞唯一键，代码只能拦住并提示「请联系管理员恢复」，
-- 而后台并没有恢复入口 —— 等于永久拉黑。
--
-- 改成 (wx_openid, deleted_at)，与 uk_sys_user_username / uk_sys_user_phone
-- 的口径一致：软删行不再占用活跃名额，同一个微信可以重新注册成新账号。
-- 重新注册出来的账号是「待审核」，必须管理员再次通过，删除动作依然有效。
ALTER TABLE `sys_user`
  DROP INDEX `uk_sys_user_wx_openid`,
  ADD UNIQUE KEY `uk_sys_user_wx_openid` (`wx_openid`, `deleted_at`);
