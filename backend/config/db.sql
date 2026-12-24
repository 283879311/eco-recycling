-- 开始初始化数据 ;
INSERT INTO sys_api VALUES (5, 'go-admin/app/admin/apis.SysLoginLog.Get-fm', '登录日志通过id获取', '/api/v1/sys-login-log/:id', 'BUS', 'GET', '2021-05-13 19:59:00.728', '2021-06-17 11:37:12.331', NULL, 0, 0);
INSERT INTO sys_api VALUES (6, 'go-admin/app/admin/apis.SysOperaLog.GetPage-fm', '操作日志列表', '/api/v1/sys-opera-log', 'BUS', 'GET', '2021-05-13 19:59:00.778', '2021-06-17 11:48:40.732', NULL, 0, 0);
INSERT INTO sys_api VALUES (7, 'go-admin/app/admin/apis.SysOperaLog.Get-fm', '操作日志通过id获取', '/api/v1/sys-opera-log/:id', 'BUS', 'GET', '2021-05-13 19:59:00.821', '2021-06-16 21:49:48.598', NULL, 0, 0);
INSERT INTO sys_api VALUES (8, 'go-admin/common/actions.IndexAction.func1', '分类列表', '/api/v1/syscategory', 'BUS', 'GET', '2021-05-13 19:59:00.870', '2021-06-13 20:53:47.883', NULL, 0, 0);
INSERT INTO sys_api VALUES (9, 'go-admin/common/actions.ViewAction.func1', '分类通过id获取', '/api/v1/syscategory/:id', 'BUS', 'GET', '2021-05-13 19:59:00.945', '2021-06-13 20:53:47.926', NULL, 0, 0);
INSERT INTO sys_api VALUES (10, 'go-admin/common/actions.IndexAction.func1', '内容列表', '/api/v1/syscontent', 'BUS', 'GET', '2021-05-13 19:59:01.005', '2021-06-13 20:53:47.966', NULL, 0, 0);
INSERT INTO sys_api VALUES (11, 'go-admin/common/actions.ViewAction.func1', '内容通过id获取', '/api/v1/syscontent/:id', 'BUS', 'GET', '2021-05-13 19:59:01.056', '2021-06-13 20:53:48.005', NULL, 0, 0);
INSERT INTO sys_api VALUES (15, 'go-admin/common/actions.IndexAction.func1', 'job列表', '/api/v1/sysjob', 'BUS', 'GET', '2021-05-13 19:59:01.248', '2021-06-13 20:53:48.169', NULL, 0, 0);
INSERT INTO sys_api VALUES (16, 'go-admin/common/actions.ViewAction.func1', 'job通过id获取', '/api/v1/sysjob/:id', 'BUS', 'GET', '2021-05-13 19:59:01.298', '2021-06-13 20:53:48.214', NULL, 0, 0);
INSERT INTO sys_api VALUES (21, 'go-admin/app/admin/apis.SysDictType.GetPage-fm', '字典类型列表', '/api/v1/dict/type', 'BUS', 'GET', '2021-05-13 19:59:01.525', '2021-06-17 11:48:40.732', NULL, 0, 0);
INSERT INTO sys_api VALUES (22, 'go-admin/app/admin/apis.SysDictType.GetAll-fm', '字典类型查询【代码生成】', '/api/v1/dict/type-option-select', 'SYS', 'GET', '2021-05-13 19:59:01.582', '2021-06-13 20:53:48.388', NULL, 0, 0);
INSERT INTO sys_api VALUES (23, 'go-admin/app/admin/apis.SysDictType.Get-fm', '字典类型通过id获取', '/api/v1/dict/type/:id', 'BUS', 'GET', '2021-05-13 19:59:01.632', '2021-06-17 11:48:40.732', NULL, 0, 0);
INSERT INTO sys_api VALUES (24, 'go-admin/app/admin/apis.SysDictData.GetPage-fm', '字典数据列表', '/api/v1/dict/data', 'BUS', 'GET', '2021-05-13 19:59:01.684', '2021-06-17 11:48:40.732', NULL, 0, 0);
INSERT INTO sys_api VALUES (25, 'go-admin/app/admin/apis.SysDictData.Get-fm', '字典数据通过code获取', '/api/v1/dict/data/:dictCode', 'BUS', 'GET', '2021-05-13 19:59:01.732', '2021-06-17 11:48:40.732', NULL, 0, 0);
INSERT INTO sys_api VALUES (26, 'go-admin/app/admin/apis.SysDictData.GetSysDictDataAll-fm', '数据字典根据key获取', '/api/v1/dict-data/option-select', 'SYS', 'GET', '2021-05-13 19:59:01.832', '2021-06-17 11:48:40.732', NULL, 0, 0);
INSERT INTO sys_api VALUES (27, 'go-admin/app/admin/apis.SysDept.GetPage-fm', '部门列表', '/api/v1/dept', 'BUS', 'GET', '2021-05-13 19:59:01.940', '2021-06-17 11:48:40.732', NULL, 0, 0);
INSERT INTO sys_api VALUES (28, 'go-admin/app/admin/apis.SysDept.Get-fm', '部门通过id获取', '/api/v1/dept/:id', 'BUS', 'GET', '2021-05-13 19:59:02.009', '2021-06-17 11:48:40.732', NULL, 0, 0);
INSERT INTO sys_api VALUES (29, 'go-admin/app/admin/apis.SysDept.Get2Tree-fm', '查询部门下拉树【角色权限-自定权限】', '/api/v1/deptTree', 'SYS', 'GET', '2021-05-13 19:59:02.050', '2021-06-17 11:48:40.732', NULL, 0, 0);
INSERT INTO sys_api VALUES (30, 'go-admin/app/admin/apis/tools.(*Gen).GetDBTableList-fm', '数据库表列表', '/api/v1/db/tables/page', 'SYS', 'GET', '2021-05-13 19:59:02.098', '2021-06-13 20:53:48.730', NULL, 0, 0);
INSERT INTO sys_api VALUES (31, 'go-admin/app/admin/apis/tools.(*Gen).GetDBColumnList-fm', '数据表列列表', '/api/v1/db/columns/page', 'SYS', 'GET', '2021-05-13 19:59:02.140', '2021-06-13 20:53:48.771', NULL, 0, 0);
INSERT INTO sys_api VALUES (32, 'go-admin/app/admin/apis/tools.Gen.GenCode-fm', '数据库表生成到项目', '/api/v1/gen/toproject/:tableId', 'SYS', 'GET', '2021-05-13 19:59:02.183', '2021-06-13 20:53:48.812', NULL, 0, 0);
INSERT INTO sys_api VALUES (33, 'go-admin/app/admin/apis/tools.Gen.GenMenuAndApi-fm', '数据库表生成到DB', '/api/v1/gen/todb/:tableId', 'SYS', 'GET', '2021-05-13 19:59:02.227', '2021-06-13 20:53:48.853', NULL, 0, 0);
INSERT INTO sys_api VALUES (34, 'go-admin/app/admin/apis/tools.(*SysTable).GetSysTablesTree-fm', '关系表数据【代码生成】', '/api/v1/gen/tabletree', 'SYS', 'GET', '2021-05-13 19:59:02.271', '2021-06-13 20:53:48.893', NULL, 0, 0);
INSERT INTO sys_api VALUES (35, 'go-admin/app/admin/apis/tools.Gen.Preview-fm', '生成预览通过id获取', '/api/v1/gen/preview/:tableId', 'SYS', 'GET', '2021-05-13 19:59:02.315', '2021-06-13 20:53:48.935', NULL, 0, 0);
INSERT INTO sys_api VALUES (36, 'go-admin/app/admin/apis/tools.Gen.GenApiToFile-fm', '生成api带文件', '/api/v1/gen/apitofile/:tableId', 'SYS', 'GET', '2021-05-13 19:59:02.357', '2021-06-13 20:53:48.977', NULL, 0, 0);
INSERT INTO sys_api VALUES (37, 'go-admin/app/admin/apis.System.GenerateCaptchaHandler-fm', '验证码获取', '/api/v1/getCaptcha', 'SYS', 'GET', '2021-05-13 19:59:02.405', '2021-06-13 20:53:49.020', NULL, 0, 0);
INSERT INTO sys_api VALUES (38, 'go-admin/app/admin/apis.SysUser.GetInfo-fm', '用户信息获取', '/api/v1/getinfo', 'SYS', 'GET', '2021-05-13 19:59:02.447', '2021-06-13 20:53:49.065', NULL, 0, 0);
INSERT INTO sys_api VALUES (39, 'go-admin/app/admin/apis.SysMenu.GetPage-fm', '菜单列表', '/api/v1/menu', 'BUS', 'GET', '2021-05-13 19:59:02.497', '2021-06-17 11:48:40.732', NULL, 0, 0);
INSERT INTO sys_api VALUES (40, 'go-admin/app/admin/apis.SysMenu.GetMenuTreeSelect-fm', '查询菜单下拉树结构【废弃】', '/api/v1/menuTreeselect', 'SYS', 'GET', '2021-05-13 19:59:02.542', '2021-06-03 22:37:21.857', NULL, 0, 0);
INSERT INTO sys_api VALUES (41, 'go-admin/app/admin/apis.SysMenu.Get-fm', '菜单通过id获取', '/api/v1/menu/:id', 'BUS', 'GET', '2021-05-13 19:59:02.584', '2021-06-17 11:48:40.732', NULL, 0, 0);
INSERT INTO sys_api VALUES (42, 'go-admin/app/admin/apis.SysMenu.GetMenuRole-fm', '角色菜单【顶部左侧菜单】', '/api/v1/menurole', 'SYS', 'GET', '2021-05-13 19:59:02.630', '2021-06-13 20:53:49.574', NULL, 0, 0);
INSERT INTO sys_api VALUES (43, 'go-admin/app/admin/apis.SysMenu.GetMenuIDS-fm', '获取角色对应的菜单id数组【废弃】', '/api/v1/menuids', 'SYS', 'GET', '2021-05-13 19:59:02.675', '2021-06-03 22:39:52.500', NULL, 0, 0);
INSERT INTO sys_api VALUES (44, 'go-admin/app/admin/apis.SysRole.GetPage-fm', '角色列表', '/api/v1/role', 'BUS', 'GET', '2021-05-13 19:59:02.720', '2021-06-17 11:48:40.732', NULL, 0, 0);
INSERT INTO sys_api VALUES (45, 'go-admin/app/admin/apis.SysMenu.GetMenuTreeSelect-fm', '菜单权限列表【角色配菜单使用】', '/api/v1/roleMenuTreeselect/:roleId', 'SYS', 'GET', '2021-05-13 19:59:02.762', '2021-06-17 11:48:40.732', NULL, 0, 0);
INSERT INTO sys_api VALUES (46, 'go-admin/app/admin/apis.SysDept.GetDeptTreeRoleSelect-fm', '角色部门结构树【自定义数据权限】', '/api/v1/roleDeptTreeselect/:roleId', 'SYS', 'GET', '2021-05-13 19:59:02.809', '2021-06-17 11:48:40.732', NULL, 0, 0);
INSERT INTO sys_api VALUES (47, 'go-admin/app/admin/apis.SysRole.Get-fm', '角色通过id获取', '/api/v1/role/:id', 'BUS', 'GET', '2021-05-13 19:59:02.850', '2021-06-17 11:48:40.732', NULL, 0, 0);
INSERT INTO sys_api VALUES (53, 'go-admin/app/admin/apis.SysConfig.GetPage-fm', '参数列表', '/api/v1/config', 'BUS', 'GET', '2021-05-13 19:59:03.116', '2021-06-17 11:48:40.732', NULL, 0, 0);
INSERT INTO sys_api VALUES (54, 'go-admin/app/admin/apis.SysConfig.Get-fm', '参数通过id获取', '/api/v1/config/:id', 'BUS', 'GET', '2021-05-13 19:59:03.157', '2021-06-17 11:48:40.732', NULL, 0, 0);
INSERT INTO sys_api VALUES (55, 'go-admin/app/admin/apis.SysConfig.GetSysConfigByKEYForService-fm', '参数通过键名搜索【基础默认配置】', '/api/v1/configKey/:configKey', 'SYS', 'GET', '2021-05-13 19:59:03.198', '2021-06-13 20:53:49.745', NULL, 0, 0);
INSERT INTO sys_api VALUES (57, 'go-admin/app/jobs/apis.SysJob.RemoveJobForService-fm', 'job移除', '/api/v1/job/remove/:id', 'BUS', 'GET', '2021-05-13 19:59:03.295', '2021-06-13 20:53:49.786', NULL, 0, 0);
INSERT INTO sys_api VALUES (58, 'go-admin/app/jobs/apis.SysJob.StartJobForService-fm', 'job启动', '/api/v1/job/start/:id', 'BUS', 'GET', '2021-05-13 19:59:03.339', '2021-06-13 20:53:49.829', NULL, 0, 0);
INSERT INTO sys_api VALUES (59, 'go-admin/app/admin/apis.SysPost.GetPage-fm', '岗位列表', '/api/v1/post', 'BUS', 'GET', '2021-05-13 19:59:03.381', '2021-06-17 11:48:40.732', NULL, 0, 0);
INSERT INTO sys_api VALUES (60, 'go-admin/app/admin/apis.SysPost.Get-fm', '岗位通过id获取', '/api/v1/post/:id', 'BUS', 'GET', '2021-05-13 19:59:03.433', '2021-06-17 11:48:40.732', NULL, 0, 0);
INSERT INTO sys_api VALUES (62, 'go-admin/app/admin/apis.SysConfig.GetSysConfigBySysApp-fm', '系统前端参数', '/api/v1/app-config', 'SYS', 'GET', '2021-05-13 19:59:03.526', '2021-06-13 20:53:49.994', NULL, 0, 0);
INSERT INTO sys_api VALUES (63, 'go-admin/app/admin/apis.SysUser.GetProfile-fm', '*用户信息获取', '/api/v1/user/profile', 'SYS', 'GET', '2021-05-13 19:59:03.567', '2021-06-13 20:53:50.038', NULL, 0, 0);
INSERT INTO sys_api VALUES (66, 'github.com/go-admin-team/go-admin-core/sdk/pkg/ws.(*Manager).WsClient-fm', '链接ws【定时任务log】', '/ws/:id/:channel', 'BUS', 'GET', '2021-05-13 19:59:03.705', '2021-06-13 20:53:50.167', NULL, 0, 0);
INSERT INTO sys_api VALUES (67, 'github.com/go-admin-team/go-admin-core/sdk/pkg/ws.(*Manager).UnWsClient-fm', '退出ws【定时任务log】', '/wslogout/:id/:channel', 'BUS', 'GET', '2021-05-13 19:59:03.756', '2021-06-13 20:53:50.209', NULL, 0, 0);
INSERT INTO sys_api VALUES (68, 'go-admin/common/middleware/handler.Ping', '*用户基本信息', '/info', 'SYS', 'GET', '2021-05-13 19:59:03.800', '2021-06-13 20:53:50.251', NULL, 0, 0);
INSERT INTO sys_api VALUES (72, 'go-admin/common/actions.CreateAction.func1', '分类创建', '/api/v1/syscategory', 'BUS', 'POST', '2021-05-13 19:59:03.982', '2021-06-13 20:53:50.336', NULL, 0, 0);
INSERT INTO sys_api VALUES (73, 'go-admin/common/actions.CreateAction.func1', '内容创建', '/api/v1/syscontent', 'BUS', 'POST', '2021-05-13 19:59:04.027', '2021-06-13 20:53:50.375', NULL, 0, 0);
INSERT INTO sys_api VALUES (76, 'go-admin/common/actions.CreateAction.func1', 'job创建', '/api/v1/sysjob', 'BUS', 'POST', '2021-05-13 19:59:04.164', '2021-06-13 20:53:50.500', NULL, 0, 0);
INSERT INTO sys_api VALUES (80, 'go-admin/app/admin/apis.SysDictData.Insert-fm', '字典数据创建', '/api/v1/dict/data', 'BUS', 'POST', '2021-05-13 19:59:04.347', '2021-06-17 11:48:40.732', NULL, 0, 0);
INSERT INTO sys_api VALUES (81, 'go-admin/app/admin/apis.SysDictType.Insert-fm', '字典类型创建', '/api/v1/dict/type', 'BUS', 'POST', '2021-05-13 19:59:04.391', '2021-06-17 11:48:40.732', NULL, 0, 0);
INSERT INTO sys_api VALUES (82, 'go-admin/app/admin/apis.SysDept.Insert-fm', '部门创建', '/api/v1/dept', 'BUS', 'POST', '2021-05-13 19:59:04.435', '2021-06-17 11:48:40.732', NULL, 0, 0);
INSERT INTO sys_api VALUES (85, 'github.com/go-admin-team/go-admin-core/sdk/pkg/jwtauth.(*GinJWTMiddleware).LoginHandler-fm', '*登录', '/api/v1/login', 'SYS', 'POST', '2021-05-13 19:59:04.597', '2021-06-13 20:53:50.784', NULL, 0, 0);
INSERT INTO sys_api VALUES (86, 'go-admin/common/middleware/handler.LogOut', '*退出', '/api/v1/logout', 'SYS', 'POST', '2021-05-13 19:59:04.642', '2021-06-13 20:53:50.824', NULL, 0, 0);
INSERT INTO sys_api VALUES (87, 'go-admin/app/admin/apis.SysConfig.Insert-fm', '参数创建', '/api/v1/config', 'BUS', 'POST', '2021-05-13 19:59:04.685', '2021-06-17 11:48:40.732', NULL, 0, 0);
INSERT INTO sys_api VALUES (88, 'go-admin/app/admin/apis.SysMenu.Insert-fm', '菜单创建', '/api/v1/menu', 'BUS', 'POST', '2021-05-13 19:59:04.777', '2021-06-17 11:48:40.732', NULL, 0, 0);
INSERT INTO sys_api VALUES (89, 'go-admin/app/admin/apis.SysPost.Insert-fm', '岗位创建', '/api/v1/post', 'BUS', 'POST', '2021-05-13 19:59:04.886', '2021-06-17 11:48:40.732', NULL, 0, 0);
INSERT INTO sys_api VALUES (90, 'go-admin/app/admin/apis.SysRole.Insert-fm', '角色创建', '/api/v1/role', 'BUS', 'POST', '2021-05-13 19:59:04.975', '2021-06-17 11:48:40.732', NULL, 0, 0);
INSERT INTO sys_api VALUES (91, 'go-admin/app/admin/apis.SysUser.InsetAvatar-fm', '*用户头像编辑', '/api/v1/user/avatar', 'SYS', 'POST', '2021-05-13 19:59:05.058', '2021-06-13 20:53:51.079', NULL, 0, 0);
INSERT INTO sys_api VALUES (92, 'go-admin/app/admin/apis.SysApi.Update-fm', '接口编辑', '/api/v1/sys-api/:id', 'BUS', 'PUT', '2021-05-13 19:59:05.122', '2021-06-17 11:48:40.732', NULL, 0, 0);
INSERT INTO sys_api VALUES (95, 'go-admin/common/actions.UpdateAction.func1', '分类编辑', '/api/v1/syscategory/:id', 'BUS', 'PUT', '2021-05-13 19:59:05.255', '2021-06-13 20:53:51.247', NULL, 0, 0);
INSERT INTO sys_api VALUES (96, 'go-admin/common/actions.UpdateAction.func1', '内容编辑', '/api/v1/syscontent/:id', 'BUS', 'PUT', '2021-05-13 19:59:05.299', '2021-06-13 20:53:51.289', NULL, 0, 0);
INSERT INTO sys_api VALUES (97, 'go-admin/common/actions.UpdateAction.func1', 'job编辑', '/api/v1/sysjob', 'BUS', 'PUT', '2021-05-13 19:59:05.343', '2021-06-13 20:53:51.331', NULL, 0, 0);
INSERT INTO sys_api VALUES (101, 'go-admin/app/admin/apis.SysDictData.Update-fm', '字典数据编辑', '/api/v1/dict/data/:dictCode', 'BUS', 'PUT', '2021-05-13 19:59:05.519', '2021-06-17 11:48:40.732', NULL, 0, 0);
INSERT INTO sys_api VALUES (102, 'go-admin/app/admin/apis.SysDictType.Update-fm', '字典类型编辑', '/api/v1/dict/type/:id', 'BUS', 'PUT', '2021-05-13 19:59:05.569', '2021-06-17 11:48:40.732', NULL, 0, 0);
INSERT INTO sys_api VALUES (103, 'go-admin/app/admin/apis.SysDept.Update-fm', '部门编辑', '/api/v1/dept/:id', 'BUS', 'PUT', '2021-05-13 19:59:05.613', '2021-06-17 11:48:40.732', NULL, 0, 0);
INSERT INTO sys_api VALUES (104, 'go-admin/app/other/apis.SysFileDir.Update-fm', '文件夹编辑', '/api/v1/file-dir/:id', 'BUS', 'PUT', '2021-05-13 19:59:05.662', '2021-06-13 20:53:51.847', NULL, 0, 0);
INSERT INTO sys_api VALUES (105, 'go-admin/app/other/apis.SysFileInfo.Update-fm', '文件编辑', '/api/v1/file-info/:id', 'BUS', 'PUT', '2021-05-13 19:59:05.709', '2021-06-13 20:53:51.892', NULL, 0, 0);
INSERT INTO sys_api VALUES (106, 'go-admin/app/admin/apis.SysRole.Update-fm', '角色编辑', '/api/v1/role/:id', 'BUS', 'PUT', '2021-05-13 19:59:05.752', '2021-06-17 11:48:40.732', NULL, 0, 0);
INSERT INTO sys_api VALUES (107, 'go-admin/app/admin/apis.SysRole.Update2DataScope-fm', '角色数据权限修改', '/api/v1/roledatascope', 'BUS', 'PUT', '2021-05-13 19:59:05.803', '2021-06-17 11:48:40.732', NULL, 0, 0);
INSERT INTO sys_api VALUES (108, 'go-admin/app/admin/apis.SysConfig.Update-fm', '参数编辑', '/api/v1/config/:id', 'BUS', 'PUT', '2021-05-13 19:59:05.848', '2021-06-17 11:48:40.732', NULL, 0, 0);
INSERT INTO sys_api VALUES (109, 'go-admin/app/admin/apis.SysMenu.Update-fm', '编辑菜单', '/api/v1/menu/:id', 'BUS', 'PUT', '2021-05-13 19:59:05.891', '2021-06-17 11:48:40.732', NULL, 0, 0);
INSERT INTO sys_api VALUES (110, 'go-admin/app/admin/apis.SysPost.Update-fm', '岗位编辑', '/api/v1/post/:id', 'BUS', 'PUT', '2021-05-13 19:59:05.934', '2021-06-17 11:48:40.732', NULL, 0, 0);
INSERT INTO sys_api VALUES (111, 'go-admin/app/admin/apis.SysUser.UpdatePwd-fm', '*用户修改密码', '/api/v1/user/pwd', 'SYS', 'PUT', '2021-05-13 19:59:05.987', '2021-06-13 20:53:51.724', NULL, 0, 0);
INSERT INTO sys_api VALUES (112, 'go-admin/common/actions.DeleteAction.func1', '分类删除', '/api/v1/syscategory', 'BUS', 'DELETE', '2021-05-13 19:59:06.030', '2021-06-13 20:53:52.237', NULL, 0, 0);
INSERT INTO sys_api VALUES (113, 'go-admin/common/actions.DeleteAction.func1', '内容删除', '/api/v1/syscontent', 'BUS', 'DELETE', '2021-05-13 19:59:06.076', '2021-06-13 20:53:52.278', NULL, 0, 0);
INSERT INTO sys_api VALUES (114, 'go-admin/app/admin/apis.SysLoginLog.Delete-fm', '登录日志删除', '/api/v1/sys-login-log', 'BUS', 'DELETE', '2021-05-13 19:59:06.118', '2021-06-17 11:48:40.732', NULL, 0, 0);
INSERT INTO sys_api VALUES (115, 'go-admin/app/admin/apis.SysOperaLog.Delete-fm', '操作日志删除', '/api/v1/sys-opera-log', 'BUS', 'DELETE', '2021-05-13 19:59:06.162', '2021-06-17 11:48:40.732', NULL, 0, 0);
INSERT INTO sys_api VALUES (116, 'go-admin/common/actions.DeleteAction.func1', 'job删除', '/api/v1/sysjob', 'BUS', 'DELETE', '2021-05-13 19:59:06.206', '2021-06-13 20:53:52.323', NULL, 0, 0);
INSERT INTO sys_api VALUES (117, 'go-admin/app/other/apis.SysChinaAreaData.Delete-fm', '行政区删除', '/api/v1/sys-area-data', 'BUS', 'DELETE', '2021-05-13 19:59:06.249', '2021-06-13 20:53:52.061', NULL, 0, 0);
INSERT INTO sys_api VALUES (120, 'go-admin/app/admin/apis.SysDictData.Delete-fm', '字典数据删除', '/api/v1/dict/data', 'BUS', 'DELETE', '2021-05-13 19:59:06.387', '2021-06-17 11:48:40.732', NULL, 0, 0);
INSERT INTO sys_api VALUES (121, 'go-admin/app/admin/apis.SysDictType.Delete-fm', '字典类型删除', '/api/v1/dict/type', 'BUS', 'DELETE', '2021-05-13 19:59:06.432', '2021-06-17 11:48:40.732', NULL, 0, 0);
INSERT INTO sys_api VALUES (122, 'go-admin/app/admin/apis.SysDept.Delete-fm', '部门删除', '/api/v1/dept/:id', 'BUS', 'DELETE', '2021-05-13 19:59:06.475', '2021-06-17 11:48:40.732', NULL, 0, 0);
INSERT INTO sys_api VALUES (123, 'go-admin/app/other/apis.SysFileDir.Delete-fm', '文件夹删除', '/api/v1/file-dir/:id', 'BUS', 'DELETE', '2021-05-13 19:59:06.520', '2021-06-13 20:53:52.539', NULL, 0, 0);
INSERT INTO sys_api VALUES (124, 'go-admin/app/other/apis.SysFileInfo.Delete-fm', '文件删除', '/api/v1/file-info/:id', 'BUS', 'DELETE', '2021-05-13 19:59:06.566', '2021-06-13 20:53:52.580', NULL, 0, 0);
INSERT INTO sys_api VALUES (125, 'go-admin/app/admin/apis.SysConfig.Delete-fm', '参数删除', '/api/v1/config', 'BUS', 'DELETE', '2021-05-13 19:59:06.612', '2021-06-17 11:48:40.732', NULL, 0, 0);
INSERT INTO sys_api VALUES (126, 'go-admin/app/admin/apis.SysMenu.Delete-fm', '删除菜单', '/api/v1/menu', 'BUS', 'DELETE', '2021-05-13 19:59:06.654', '2021-06-17 11:48:40.732', NULL, 0, 0);
INSERT INTO sys_api VALUES (127, 'go-admin/app/admin/apis.SysPost.Delete-fm', '岗位删除', '/api/v1/post/:id', 'BUS', 'DELETE', '2021-05-13 19:59:06.702', '2021-06-17 11:48:40.732', NULL, 0, 0);
INSERT INTO sys_api VALUES (128, 'go-admin/app/admin/apis.SysRole.Delete-fm', '角色删除', '/api/v1/role', 'BUS', 'DELETE', '2021-05-13 19:59:06.746', '2021-06-17 11:48:40.732', NULL, 0, 0);
INSERT INTO sys_api VALUES (131, 'github.com/go-admin-team/go-admin-core/tools/transfer.Handler.func1', '系统指标', '/api/v1/metrics', 'SYS', 'GET', '2021-05-17 22:13:55.933', '2021-06-13 20:53:49.614', NULL, 0, 0);
INSERT INTO sys_api VALUES (132, 'go-admin/app/other/router.registerMonitorRouter.func1', '健康状态', '/api/v1/health', 'SYS', 'GET', '2021-05-17 22:13:56.285', '2021-06-13 20:53:49.951', NULL, 0, 0);
INSERT INTO sys_api VALUES (133, 'go-admin/app/admin/apis.HelloWorld', '项目默认接口', '/', 'SYS', 'GET', '2021-05-24 10:30:44.553', '2021-06-13 20:53:47.406', NULL, 0, 0);
INSERT INTO sys_api VALUES (134, 'go-admin/app/other/apis.ServerMonitor.ServerInfo-fm', '服务器基本状态', '/api/v1/server-monitor', 'SYS', 'GET', '2021-05-24 10:30:44.937', '2021-06-13 20:53:48.255', NULL, 0, 0);
INSERT INTO sys_api VALUES (135, 'go-admin/app/admin/apis.SysApi.GetPage-fm', '接口列表', '/api/v1/sys-api', 'BUS', 'GET', '2021-05-24 11:37:53.303', '2021-06-17 11:48:40.732', NULL, 0, 0);
INSERT INTO sys_api VALUES (136, 'go-admin/app/admin/apis.SysApi.Get-fm', '接口通过id获取', '/api/v1/sys-api/:id', 'BUS', 'GET', '2021-05-24 11:37:53.359', '2021-06-17 11:48:40.732', NULL, 0, 0);
INSERT INTO sys_api VALUES (137, 'go-admin/app/admin/apis.SysLoginLog.GetPage-fm', '登录日志列表', '/api/v1/sys-login-log', 'BUS', 'GET', '2021-05-24 11:47:30.397', '2021-06-17 11:48:40.732', NULL, 0, 0);
INSERT INTO sys_api VALUES (138, 'go-admin/app/other/apis.File.UploadFile-fm', '文件上传', '/api/v1/public/uploadFile', 'SYS', 'POST', '2021-05-25 19:16:18.493', '2021-06-13 20:53:50.866', NULL, 0, 0);
INSERT INTO sys_api VALUES (139, 'go-admin/app/admin/apis.SysConfig.Update2Set-fm', '参数信息修改【参数配置】', '/api/v1/set-config', 'BUS', 'PUT', '2021-05-27 09:45:14.853', '2021-06-17 11:48:40.732', NULL, 0, 0);
INSERT INTO sys_api VALUES (140, 'go-admin/app/admin/apis.SysConfig.Get2Set-fm', '参数获取全部【配置使用】', '/api/v1/set-config', 'BUS', 'GET', '2021-05-27 11:54:14.384', '2021-06-17 11:48:40.732', NULL, 0, 0);
INSERT INTO sys_api VALUES (141, 'go-admin/app/admin/apis.SysUser.GetPage-fm', '管理员列表', '/api/v1/sys-user', 'BUS', 'GET', '2021-06-13 19:24:57.111', '2021-06-17 20:31:14.318', NULL, 0, 0);
INSERT INTO sys_api VALUES (142, 'go-admin/app/admin/apis.SysUser.Get-fm', '管理员通过id获取', '/api/v1/sys-user/:id', 'BUS', 'GET', '2021-06-13 19:24:57.188', '2021-06-17 20:31:14.318', NULL, 0, 0);
INSERT INTO sys_api VALUES (143, 'go-admin/app/admin/apis/tools.(*SysTable).GetSysTablesInfo-fm', '', '/api/v1/sys/tables/info', '', 'GET', '2021-06-13 19:24:57.437', '2021-06-13 20:53:48.047', NULL, 0, 0);
INSERT INTO sys_api VALUES (144, 'go-admin/app/admin/apis/tools.(*SysTable).GetSysTables-fm', '', '/api/v1/sys/tables/info/:tableId', '', 'GET', '2021-06-13 19:24:57.510', '2021-06-13 20:53:48.088', NULL, 0, 0);
INSERT INTO sys_api VALUES (145, 'go-admin/app/admin/apis/tools.(*SysTable).GetSysTableList-fm', '', '/api/v1/sys/tables/page', '', 'GET', '2021-06-13 19:24:57.582', '2021-06-13 20:53:48.128', NULL, 0, 0);
INSERT INTO sys_api VALUES (146, 'github.com/gin-gonic/gin.(*RouterGroup).createStaticHandler.func1', '', '/static/*filepath', '', 'GET', '2021-06-13 19:24:59.641', '2021-06-13 20:53:50.081', NULL, 0, 0);
INSERT INTO sys_api VALUES (147, 'github.com/swaggo/gin-swagger.CustomWrapHandler.func1', '', '/swagger/*any', '', 'GET', '2021-06-13 19:24:59.713', '2021-06-13 20:53:50.123', NULL, 0, 0);
INSERT INTO sys_api VALUES (148, 'github.com/gin-gonic/gin.(*RouterGroup).createStaticHandler.func1', '', '/form-generator/*filepath', '', 'GET', '2021-06-13 19:24:59.914', '2021-06-13 20:53:50.295', NULL, 0, 0);
INSERT INTO sys_api VALUES (149, 'go-admin/app/admin/apis/tools.(*SysTable).InsertSysTable-fm', '', '/api/v1/sys/tables/info', '', 'POST', '2021-06-13 19:25:00.163', '2021-06-13 20:53:50.539', NULL, 0, 0);
INSERT INTO sys_api VALUES (150, 'go-admin/app/admin/apis.SysUser.Insert-fm', '管理员创建', '/api/v1/sys-user', 'BUS', 'POST', '2021-06-13 19:25:00.233', '2021-06-17 20:31:14.318', NULL, 0, 0);
INSERT INTO sys_api VALUES (151, 'go-admin/app/admin/apis.SysUser.Update-fm', '管理员编辑', '/api/v1/sys-user', 'BUS', 'PUT', '2021-06-13 19:25:00.986', '2021-06-17 20:31:14.318', NULL, 0, 0);
INSERT INTO sys_api VALUES (152, 'go-admin/app/admin/apis/tools.(*SysTable).UpdateSysTable-fm', '', '/api/v1/sys/tables/info', '', 'PUT', '2021-06-13 19:25:01.149', '2021-06-13 20:53:51.375', NULL, 0, 0);
INSERT INTO sys_api VALUES (153, 'go-admin/app/admin/apis.SysRole.Update2Status-fm', '', '/api/v1/role-status', '', 'PUT', '2021-06-13 19:25:01.446', '2021-06-13 20:53:51.636', NULL, 0, 0);
INSERT INTO sys_api VALUES (154, 'go-admin/app/admin/apis.SysUser.ResetPwd-fm', '', '/api/v1/user/pwd/reset', '', 'PUT', '2021-06-13 19:25:01.601', '2021-06-13 20:53:51.764', NULL, 0, 0);
INSERT INTO sys_api VALUES (155, 'go-admin/app/admin/apis.SysUser.UpdateStatus-fm', '', '/api/v1/user/status', '', 'PUT', '2021-06-13 19:25:01.671', '2021-06-13 20:53:51.806', NULL, 0, 0);
INSERT INTO sys_api VALUES (156, 'go-admin/app/admin/apis.SysUser.Delete-fm', '管理员删除', '/api/v1/sys-user', 'BUS', 'DELETE', '2021-06-13 19:25:02.043', '2021-06-17 20:31:14.318', NULL, 0, 0);
INSERT INTO sys_api VALUES (157, 'go-admin/app/admin/apis/tools.(*SysTable).DeleteSysTables-fm', '', '/api/v1/sys/tables/info/:tableId', '', 'DELETE', '2021-06-13 19:25:02.283', '2021-06-13 20:53:52.367', NULL, 0, 0);
INSERT INTO sys_api VALUES (158, 'github.com/gin-gonic/gin.(*RouterGroup).createStaticHandler.func1', '', '/static/*filepath', '', 'HEAD', '2021-06-13 19:25:02.734', '2021-06-13 20:53:52.791', NULL, 0, 0);
INSERT INTO sys_api VALUES (159, 'github.com/gin-gonic/gin.(*RouterGroup).createStaticHandler.func1', '', '/form-generator/*filepath', '', 'HEAD', '2021-06-13 19:25:02.808', '2021-06-13 20:53:52.838', NULL, 0, 0);

INSERT INTO sys_config VALUES (1, '皮肤样式', 'sys_index_skinName', 'skin-green', 'Y', '0', '主框架页-默认皮肤样式名称:蓝色 skin-blue、绿色 skin-green、紫色 skin-purple、红色 skin-red、黄色 skin-yellow', 1, 1, '2021-05-13 19:56:37.913', '2021-06-05 13:50:13.123', NULL);
INSERT INTO sys_config VALUES (2, '初始密码', 'sys_user_initPassword', '123456', 'Y', '0', '用户管理-账号初始密码:123456', 1, 1, '2021-05-13 19:56:37.913', '2021-05-13 19:56:37.913', NULL);
INSERT INTO sys_config VALUES (3, '侧栏主题', 'sys_index_sideTheme', 'theme-dark', 'Y', '0', '主框架页-侧边栏主题:深色主题theme-dark，浅色主题theme-light', 1, 1, '2021-05-13 19:56:37.913', '2021-05-13 19:56:37.913', NULL);
INSERT INTO sys_config VALUES (4, '系统名称', 'sys_app_name', 'go-admin管理系统', 'Y', '1', '', 1, 0, '2021-03-17 08:52:06.067', '2021-05-28 10:08:25.248', NULL);
INSERT INTO sys_config VALUES (5, '系统logo', 'sys_app_logo', 'https://doc-image.zhangwj.com/img/go-admin.png', 'Y', '1', '', 1, 0, '2021-03-17 08:53:19.462', '2021-03-17 08:53:19.462', NULL);

INSERT INTO sys_dept VALUES (1, 0, '/0/1/', '爱拓科技', 0, 'aituo', '13782218188', 'atuo@aituo.com', '2', 1, 1, '2021-05-13 19:56:37.913', '2021-06-05 17:06:44.960', NULL);
INSERT INTO sys_dept VALUES (7, 1, '/0/1/7/', '研发部', 1, 'aituo', '13782218188', 'atuo@aituo.com', '2', 1, 1, '2021-05-13 19:56:37.913', '2021-06-16 21:35:00.109', NULL);
INSERT INTO sys_dept VALUES (8, 1, '/0/1/8/', '运维部', 0, 'aituo', '13782218188', 'atuo@aituo.com', '2', 1, 1, '2021-05-13 19:56:37.913', '2021-06-16 21:41:39.747', NULL);
INSERT INTO sys_dept VALUES (9, 1, '/0/1/9/', '客服部', 0, 'aituo', '13782218188', 'atuo@aituo.com', '2', 1, 1, '2021-05-13 19:56:37.913', '2021-06-05 17:07:05.993', NULL);
INSERT INTO sys_dept VALUES (10, 1, '/0/1/10/', '人力资源', 3, 'aituo', '13782218188', 'atuo@aituo.com', '1', 1, 1, '2021-05-13 19:56:37.913', '2021-06-05 17:07:08.503', NULL);

INSERT INTO sys_dict_data VALUES (1, 0, '正常', '2', 'sys_normal_disable', '', '', '', '2', '', '系统正常', 1, 1, '2021-05-13 19:56:37.914', '2021-05-13 19:56:40.168', NULL);
INSERT INTO sys_dict_data VALUES (2, 0, '停用', '1', 'sys_normal_disable', '', '', '', '2', '', '系统停用', 1, 1, '2021-05-13 19:56:37.914', '2021-05-13 19:56:37.914', NULL);
INSERT INTO sys_dict_data VALUES (3, 0, '男', '0', 'sys_user_sex', '', '', '', '2', '', '性别男', 1, 1, '2021-05-13 19:56:37.914', '2021-05-13 19:56:37.914', NULL);
INSERT INTO sys_dict_data VALUES (4, 0, '女', '1', 'sys_user_sex', '', '', '', '2', '', '性别女', 1, 1, '2021-05-13 19:56:37.914', '2021-05-13 19:56:37.914', NULL);
INSERT INTO sys_dict_data VALUES (5, 0, '未知', '2', 'sys_user_sex', '', '', '', '2', '', '性别未知', 1, 1, '2021-05-13 19:56:37.914', '2021-05-13 19:56:37.914', NULL);
INSERT INTO sys_dict_data VALUES (6, 0, '显示', '0', 'sys_show_hide', '', '', '', '2', '', '显示菜单', 1, 1, '2021-05-13 19:56:37.914', '2021-05-13 19:56:37.914', NULL);
INSERT INTO sys_dict_data VALUES (7, 0, '隐藏', '1', 'sys_show_hide', '', '', '', '2', '', '隐藏菜单', 1, 1, '2021-05-13 19:56:37.914', '2021-05-13 19:56:37.914', NULL);
INSERT INTO sys_dict_data VALUES (8, 0, '是', 'Y', 'sys_yes_no', '', '', '', '2', '', '系统默认是', 1, 1, '2021-05-13 19:56:37.914', '2021-05-13 19:56:37.914', NULL);
INSERT INTO sys_dict_data VALUES (9, 0, '否', 'N', 'sys_yes_no', '', '', '', '2', '', '系统默认否', 1, 1, '2021-05-13 19:56:37.914', '2021-05-13 19:56:37.914', NULL);
INSERT INTO sys_dict_data VALUES (10, 0, '正常', '2', 'sys_job_status', '', '', '', '2', '', '正常状态', 1, 1, '2021-05-13 19:56:37.914', '2021-05-13 19:56:37.914', NULL);
INSERT INTO sys_dict_data VALUES (11, 0, '停用', '1', 'sys_job_status', '', '', '', '2', '', '停用状态', 1, 1, '2021-05-13 19:56:37.914', '2021-05-13 19:56:37.914', NULL);
INSERT INTO sys_dict_data VALUES (12, 0, '默认', 'DEFAULT', 'sys_job_group', '', '', '', '2', '', '默认分组', 1, 1, '2021-05-13 19:56:37.914', '2021-05-13 19:56:37.914', NULL);
INSERT INTO sys_dict_data VALUES (13, 0, '系统', 'SYSTEM', 'sys_job_group', '', '', '', '2', '', '系统分组', 1, 1, '2021-05-13 19:56:37.914', '2021-05-13 19:56:37.914', NULL);
INSERT INTO sys_dict_data VALUES (14, 0, '通知', '1', 'sys_notice_type', '', '', '', '2', '', '通知', 1, 1, '2021-05-13 19:56:37.914', '2021-05-13 19:56:37.914', NULL);
INSERT INTO sys_dict_data VALUES (15, 0, '公告', '2', 'sys_notice_type', '', '', '', '2', '', '公告', 1, 1, '2021-05-13 19:56:37.914', '2021-05-13 19:56:37.914', NULL);
INSERT INTO sys_dict_data VALUES (16, 0, '正常', '2', 'sys_common_status', '', '', '', '2', '', '正常状态', 1, 1, '2021-05-13 19:56:37.914', '2021-05-13 19:56:37.914', NULL);
INSERT INTO sys_dict_data VALUES (17, 0, '关闭', '1', 'sys_common_status', '', '', '', '2', '', '关闭状态', 1, 1, '2021-05-13 19:56:37.914', '2021-05-13 19:56:37.914', NULL);
INSERT INTO sys_dict_data VALUES (18, 0, '新增', '1', 'sys_oper_type', '', '', '', '2', '', '新增操作', 1, 1, '2021-05-13 19:56:37.914', '2021-05-13 19:56:37.914', NULL);
INSERT INTO sys_dict_data VALUES (19, 0, '修改', '2', 'sys_oper_type', '', '', '', '2', '', '修改操作', 1, 1, '2021-05-13 19:56:37.914', '2021-05-13 19:56:37.914', NULL);
INSERT INTO sys_dict_data VALUES (20, 0, '删除', '3', 'sys_oper_type', '', '', '', '2', '', '删除操作', 1, 1, '2021-05-13 19:56:37.914', '2021-05-13 19:56:37.914', NULL);
INSERT INTO sys_dict_data VALUES (21, 0, '授权', '4', 'sys_oper_type', '', '', '', '2', '', '授权操作', 1, 1, '2021-05-13 19:56:37.914', '2021-05-13 19:56:37.914', NULL);
INSERT INTO sys_dict_data VALUES (22, 0, '导出', '5', 'sys_oper_type', '', '', '', '2', '', '导出操作', 1, 1, '2021-05-13 19:56:37.914', '2021-05-13 19:56:37.914', NULL);
INSERT INTO sys_dict_data VALUES (23, 0, '导入', '6', 'sys_oper_type', '', '', '', '2', '', '导入操作', 1, 1, '2021-05-13 19:56:37.914', '2021-05-13 19:56:37.914', NULL);
INSERT INTO sys_dict_data VALUES (24, 0, '强退', '7', 'sys_oper_type', '', '', '', '2', '', '强退操作', 1, 1, '2021-05-13 19:56:37.914', '2021-05-13 19:56:37.914', NULL);
INSERT INTO sys_dict_data VALUES (25, 0, '生成代码', '8', 'sys_oper_type', '', '', '', '2', '', '生成操作', 1, 1, '2021-05-13 19:56:37.914', '2021-05-13 19:56:37.914', NULL);
INSERT INTO sys_dict_data VALUES (26, 0, '清空数据', '9', 'sys_oper_type', '', '', '', '2', '', '清空操作', 1, 1, '2021-05-13 19:56:37.914', '2021-05-13 19:56:37.914', NULL);
INSERT INTO sys_dict_data VALUES (27, 0, '成功', '0', 'sys_notice_status', '', '', '', '2', '', '成功状态', 1, 1, '2021-05-13 19:56:37.914', '2021-05-13 19:56:37.914', NULL);
INSERT INTO sys_dict_data VALUES (28, 0, '失败', '1', 'sys_notice_status', '', '', '', '2', '', '失败状态', 1, 1, '2021-05-13 19:56:37.914', '2021-05-13 19:56:37.914', NULL);
INSERT INTO sys_dict_data VALUES (29, 0, '登录', '10', 'sys_oper_type', '', '', '', '2', '', '登录操作', 1, 1, '2021-05-13 19:56:37.914', '2021-05-13 19:56:37.914', NULL);
INSERT INTO sys_dict_data VALUES (30, 0, '退出', '11', 'sys_oper_type', '', '', '', '2', '', '', 1, 1, '2021-05-13 19:56:37.914', '2021-05-13 19:56:37.914', NULL);
INSERT INTO sys_dict_data VALUES (31, 0, '获取验证码', '12', 'sys_oper_type', '', '', '', '2', '', '获取验证码', 1, 1, '2021-05-13 19:56:37.914', '2021-05-13 19:56:37.914', NULL);
INSERT INTO sys_dict_data VALUES (32, 0, '正常', '1', 'sys_content_status', '', '', '', '1', '', '', 1, 1, '2021-05-13 19:56:40.845', '2021-05-13 19:56:40.845', NULL);
INSERT INTO sys_dict_data VALUES (33, 1, '禁用', '2', 'sys_content_status', '', '', '', '1', '', '', 1, 1, '2021-05-13 19:56:40.845', '2021-05-13 19:56:40.845', NULL);

INSERT INTO sys_dict_type VALUES (1, '系统开关', 'sys_normal_disable', '2', '系统开关列表', 1, 1, '2021-05-13 19:56:37.914', '2021-05-13 19:56:37.914', NULL);
INSERT INTO sys_dict_type VALUES (2, '用户性别', 'sys_user_sex', '2', '用户性别列表', 1, 1, '2021-05-13 19:56:37.914', '2021-05-13 19:56:37.914', NULL);
INSERT INTO sys_dict_type VALUES (3, '菜单状态', 'sys_show_hide', '2', '菜单状态列表', 1, 1, '2021-05-13 19:56:37.914', '2021-05-13 19:56:37.914', NULL);
INSERT INTO sys_dict_type VALUES (4, '系统是否', 'sys_yes_no', '2', '系统是否列表', 1, 1, '2021-05-13 19:56:37.914', '2021-05-13 19:56:37.914', NULL);
INSERT INTO sys_dict_type VALUES (5, '任务状态', 'sys_job_status', '2', '任务状态列表', 1, 1, '2021-05-13 19:56:37.914', '2021-05-13 19:56:37.914', NULL);
INSERT INTO sys_dict_type VALUES (6, '任务分组', 'sys_job_group', '2', '任务分组列表', 1, 1, '2021-05-13 19:56:37.914', '2021-05-13 19:56:37.914', NULL);
INSERT INTO sys_dict_type VALUES (7, '通知类型', 'sys_notice_type', '2', '通知类型列表', 1, 1, '2021-05-13 19:56:37.914', '2021-05-13 19:56:37.914', NULL);
INSERT INTO sys_dict_type VALUES (8, '系统状态', 'sys_common_status', '2', '登录状态列表', 1, 1, '2021-05-13 19:56:37.914', '2021-05-13 19:56:37.914', NULL);
INSERT INTO sys_dict_type VALUES (9, '操作类型', 'sys_oper_type', '2', '操作类型列表', 1, 1, '2021-05-13 19:56:37.914', '2021-05-13 19:56:37.914', NULL);
INSERT INTO sys_dict_type VALUES (10, '通知状态', 'sys_notice_status', '2', '通知状态列表', 1, 1, '2021-05-13 19:56:37.914', '2021-05-13 19:56:37.914', NULL);
INSERT INTO sys_dict_type VALUES (11, '内容状态', 'sys_content_status', '2', '', 1, 1, '2021-05-13 19:56:40.813', '2021-05-13 19:56:40.813', NULL);

INSERT INTO sys_job VALUES (1, '接口测试', 'DEFAULT', 1, '0/5 * * * * ', 'http://localhost:8000', '', 1, 1, 1, 0, '2021-05-13 19:56:37.914', '2021-06-14 20:59:55.417', NULL, 1, 1);
INSERT INTO sys_job VALUES (2, '函数测试', 'DEFAULT', 2, '0/5 * * * * ', 'ExamplesOne', '参数', 1, 1, 1, 0, '2021-05-13 19:56:37.914', '2021-05-31 23:55:37.221', NULL, 1, 1);

INSERT INTO sys_menu VALUES (2, 'Admin', '系统管理', 'api-server', '/admin', '/0/2', 'M', '无', '', 0, true, '', 'Layout', 10, '0', '1', 0, 1, '2021-05-20 21:58:45.679', '2021-06-17 11:48:40.703', NULL);
INSERT INTO sys_menu VALUES (3, 'SysUserManage', '用户管理', 'user', '/admin/sys-user', '/0/2/3', 'C', '无', 'admin:sysUser:list', 2, false, '', '/admin/sys-user/index', 10, '0', '1', 0, 1, '2021-05-20 22:08:44.526', '2021-06-17 20:31:14.305', NULL);
INSERT INTO sys_menu VALUES (43, '', '新增管理员', 'app-group-fill', '', '/0/2/3/43', 'F', 'POST', 'admin:sysUser:add', 3, false, '', '', 10, '0', '1', 0, 1, '2021-05-20 22:08:44.526', '2021-06-17 20:31:14.305', NULL);
INSERT INTO sys_menu VALUES (44, '', '查询管理员', 'app-group-fill', '', '/0/2/3/44', 'F', 'GET', 'admin:sysUser:query', 3, false, '', '', 40, '0', '1', 0, 1, '2021-05-20 22:08:44.526', '2021-06-17 20:31:14.305', NULL);
INSERT INTO sys_menu VALUES (45, '', '修改管理员', 'app-group-fill', '', '/0/2/3/45', 'F', 'PUT', 'admin:sysUser:edit', 3, false, '', '', 30, '0', '1', 0, 1, '2021-05-20 22:08:44.526', '2021-06-17 20:31:14.305', NULL);
INSERT INTO sys_menu VALUES (46, '', '删除管理员', 'app-group-fill', '', '/0/2/3/46', 'F', 'DELETE', 'admin:sysUser:remove', 3, false, '', '', 20, '0', '1', 0, 1, '2021-05-20 22:08:44.526', '2021-06-17 20:31:14.305', NULL);
INSERT INTO sys_menu VALUES (51, 'SysMenuManage', '菜单管理', 'tree-table', '/admin/sys-menu', '/0/2/51', 'C', '无', 'admin:sysMenu:list', 2, true, '', '/admin/sys-menu/index', 30, '0', '1', 0, 1, '2021-05-20 22:08:44.526', '2021-06-17 11:48:40.703', NULL);
INSERT INTO sys_menu VALUES (52, 'SysRoleManage', '角色管理', 'peoples', '/admin/sys-role', '/0/2/52', 'C', '无', 'admin:sysRole:list', 2, true, '', '/admin/sys-role/index', 20, '0', '1', 0, 1, '2021-05-20 22:08:44.526', '2021-06-17 11:48:40.703', NULL);
INSERT INTO sys_menu VALUES (56, 'SysDeptManage', '部门管理', 'tree', '/admin/sys-dept', '/0/2/56', 'C', '无', 'admin:sysDept:list', 2, false, '', '/admin/sys-dept/index', 40, '0', '1', 0, 1, '2021-05-20 22:08:44.526', '2021-06-17 11:48:40.703', NULL);
INSERT INTO sys_menu VALUES (57, 'SysPostManage', '岗位管理', 'pass', '/admin/sys-post', '/0/2/57', 'C', '无', 'admin:sysPost:list', 2, false, '', '/admin/sys-post/index', 50, '0', '1', 0, 1, '2021-05-20 22:08:44.526', '2021-06-17 11:48:40.703', NULL);
INSERT INTO sys_menu VALUES (58, 'Dict', '字典管理', 'education', '/admin/dict', '/0/2/58', 'C', '无', 'admin:sysDictType:list', 2, false, '', '/admin/dict/index', 60, '0', '1', 0, 1, '2021-05-20 22:08:44.526', '2021-06-17 11:48:40.703', NULL);
INSERT INTO sys_menu VALUES (59, 'SysDictDataManage', '字典数据', 'education', '/admin/dict/data/:dictId', '/0/2/59', 'C', '无', 'admin:sysDictData:list', 2, false, '', '/admin/dict/data', 100, '1', '1', 0, 1, '2021-05-20 22:08:44.526', '2021-06-17 11:48:40.703', NULL);
INSERT INTO sys_menu VALUES (60, 'Tools', '开发工具', 'dev-tools', '/dev-tools', '/0/60', 'M', '无', '', 0, false, '', 'Layout', 40, '0', '1', 1, 1, '2020-04-11 15:52:48.000', '2021-06-05 22:15:03.465', NULL);
INSERT INTO sys_menu VALUES (61, 'Swagger', '系统接口', 'guide', '/dev-tools/swagger', '/0/60/61', 'C', '无', '', 60, false, '', '/dev-tools/swagger/index', 1, '0', '1', 1, 1, '2020-04-11 15:52:48.000', '2021-06-05 22:15:03.465', NULL);
INSERT INTO sys_menu VALUES (62, 'SysConfigManage', '参数管理', 'swagger', '/admin/sys-config', '/0/2/62', 'C', '无', 'admin:sysConfig:list', 2, false, '', '/admin/sys-config/index', 70, '0', '1', 0, 1, '2021-05-20 22:08:44.526', '2021-06-17 11:48:40.703', NULL);
INSERT INTO sys_menu VALUES (211, 'Log', '日志管理', 'log', '/log', '/0/2/211', 'M', '', '', 2, false, '', '/log/index', 80, '0', '1', 0, 1, '2021-05-20 22:08:44.526', '2021-06-17 11:48:40.703', NULL);
INSERT INTO sys_menu VALUES (212, 'SysLoginLogManage', '登录日志', 'logininfor', '/admin/sys-login-log', '/0/2/211/212', 'C', '', 'admin:sysLoginLog:list', 211, false, '', '/admin/sys-login-log/index', 1, '0', '1', 0, 1, '2021-05-20 22:08:44.526', '2021-06-17 11:48:40.703', NULL);
INSERT INTO sys_menu VALUES (216, 'OperLog', '操作日志', 'skill', '/admin/sys-oper-log', '/0/2/211/216', 'C', '', 'admin:sysOperLog:list', 211, false, '', '/admin/sys-oper-log/index', 1, '0', '1', 0, 1, '2021-05-20 22:08:44.526', '2021-06-17 11:48:40.703', NULL);
INSERT INTO sys_menu VALUES (220, '', '新增菜单', 'app-group-fill', '', '/0/2/51/220', 'F', '', 'admin:sysMenu:add', 51, false, '', '', 1, '0', '1', 1, 1, '2020-04-11 15:52:48.000', '2021-06-17 11:48:40.703', NULL);
INSERT INTO sys_menu VALUES (221, '', '修改菜单', 'app-group-fill', '', '/0/2/51/221', 'F', '', 'admin:sysMenu:edit', 51, false, '', '', 1, '0', '1', 1, 1, '2020-04-11 15:52:48.000', '2021-06-17 11:48:40.703', NULL);
INSERT INTO sys_menu VALUES (222, '', '查询菜单', 'app-group-fill', '', '/0/2/51/222', 'F', '', 'admin:sysMenu:query', 51, false, '', '', 1, '0', '1', 1, 1, '2020-04-11 15:52:48.000', '2021-06-17 11:48:40.703', NULL);
INSERT INTO sys_menu VALUES (223, '', '删除菜单', 'app-group-fill', '', '/0/2/51/223', 'F', '', 'admin:sysMenu:remove', 51, false, '', '', 1, '0', '1', 1, 1, '2020-04-11 15:52:48.000', '2021-06-17 11:48:40.703', NULL);
INSERT INTO sys_menu VALUES (224, '', '新增角色', 'app-group-fill', '', '/0/2/52/224', 'F', '', 'admin:sysRole:add', 52, false, '', '', 1, '0', '1', 1, 1, '2020-04-11 15:52:48.000', '2021-06-17 11:48:40.703', NULL);
INSERT INTO sys_menu VALUES (225, '', '查询角色', 'app-group-fill', '', '/0/2/52/225', 'F', '', 'admin:sysRole:query', 52, false, '', '', 1, '0', '1', 1, 1, '2020-04-11 15:52:48.000', '2021-06-17 11:48:40.703', NULL);
INSERT INTO sys_menu VALUES (226, '', '修改角色', 'app-group-fill', '', '/0/2/52/226', 'F', '', 'admin:sysRole:update', 52, false, '', '', 1, '0', '1', 1, 1, '2020-04-11 15:52:48.000', '2021-06-17 11:48:40.703', NULL);
INSERT INTO sys_menu VALUES (227, '', '删除角色', 'app-group-fill', '', '/0/2/52/227', 'F', '', 'admin:sysRole:remove', 52, false, '', '', 1, '0', '1', 1, 1, '2020-04-11 15:52:48.000', '2021-06-17 11:48:40.703', NULL);
INSERT INTO sys_menu VALUES (228, '', '查询部门', 'app-group-fill', '', '/0/2/56/228', 'F', '', 'admin:sysDept:query', 56, false, '', '', 40, '0', '1', 0, 1, '2021-05-20 22:08:44.526', '2021-06-17 11:48:40.703', NULL);
INSERT INTO sys_menu VALUES (229, '', '新增部门', 'app-group-fill', '', '/0/2/56/229', 'F', '', 'admin:sysDept:add', 56, false, '', '', 10, '0', '1', 0, 1, '2021-05-20 22:08:44.526', '2021-06-17 11:48:40.703', NULL);
INSERT INTO sys_menu VALUES (230, '', '修改部门', 'app-group-fill', '', '/0/2/56/230', 'F', '', 'admin:sysDept:edit', 56, false, '', '', 30, '0', '1', 0, 1, '2021-05-20 22:08:44.526', '2021-06-17 11:48:40.703', NULL);
INSERT INTO sys_menu VALUES (231, '', '删除部门', 'app-group-fill', '', '/0/2/56/231', 'F', '', 'admin:sysDept:remove', 56, false, '', '', 20, '0', '1', 0, 1, '2021-05-20 22:08:44.526', '2021-06-17 11:48:40.703', NULL);
INSERT INTO sys_menu VALUES (232, '', '查询岗位', 'app-group-fill', '', '/0/2/57/232', 'F', '', 'admin:sysPost:query', 57, false, '', '', 0, '0', '1', 1, 1, '2020-04-11 15:52:48.000', '2021-06-17 11:48:40.703', NULL);
INSERT INTO sys_menu VALUES (233, '', '新增岗位', 'app-group-fill', '', '/0/2/57/233', 'F', '', 'admin:sysPost:add', 57, false, '', '', 0, '0', '1', 1, 1, '2020-04-11 15:52:48.000', '2021-06-17 11:48:40.703', NULL);
INSERT INTO sys_menu VALUES (234, '', '修改岗位', 'app-group-fill', '', '/0/2/57/234', 'F', '', 'admin:sysPost:edit', 57, false, '', '', 0, '0', '1', 1, 1, '2020-04-11 15:52:48.000', '2021-06-17 11:48:40.703', NULL);
INSERT INTO sys_menu VALUES (235, '', '删除岗位', 'app-group-fill', '', '/0/2/57/235', 'F', '', 'admin:sysPost:remove', 57, false, '', '', 0, '0', '1', 1, 1, '2020-04-11 15:52:48.000', '2021-06-17 11:48:40.703', NULL);
INSERT INTO sys_menu VALUES (236, '', '查询字典', 'app-group-fill', '', '/0/2/58/236', 'F', '', 'admin:sysDictType:query', 58, false, '', '', 0, '0', '1', 1, 1, '2020-04-11 15:52:48.000', '2021-06-17 11:48:40.703', NULL);
INSERT INTO sys_menu VALUES (237, '', '新增类型', 'app-group-fill', '', '/0/2/58/237', 'F', '', 'admin:sysDictType:add', 58, false, '', '', 0, '0', '1', 1, 1, '2020-04-11 15:52:48.000', '2021-06-17 11:48:40.703', NULL);
INSERT INTO sys_menu VALUES (238, '', '修改类型', 'app-group-fill', '', '/0/2/58/238', 'F', '', 'admin:sysDictType:edit', 58, false, '', '', 0, '0', '1', 1, 1, '2020-04-11 15:52:48.000', '2021-06-17 11:48:40.703', NULL);
INSERT INTO sys_menu VALUES (239, '', '删除类型', 'app-group-fill', '', '/0/2/58/239', 'F', '', 'system:sysdicttype:remove', 58, false, '', '', 0, '0', '1', 1, 1, '2020-04-11 15:52:48.000', '2021-06-17 11:48:40.703', NULL);
INSERT INTO sys_menu VALUES (240, '', '查询数据', 'app-group-fill', '', '/0/2/59/240', 'F', '', 'admin:sysDictData:query', 59, false, '', '', 0, '0', '1', 1, 1, '2020-04-11 15:52:48.000', '2021-06-17 11:48:40.703', NULL);
INSERT INTO sys_menu VALUES (241, '', '新增数据', 'app-group-fill', '', '/0/2/59/241', 'F', '', 'admin:sysDictData:add', 59, false, '', '', 0, '0', '1', 1, 1, '2020-04-11 15:52:48.000', '2021-06-17 11:48:40.703', NULL);
INSERT INTO sys_menu VALUES (242, '', '修改数据', 'app-group-fill', '', '/0/2/59/242', 'F', '', 'admin:sysDictData:edit', 59, false, '', '', 0, '0', '1', 1, 1, '2020-04-11 15:52:48.000', '2021-06-17 11:48:40.703', NULL);
INSERT INTO sys_menu VALUES (243, '', '删除数据', 'app-group-fill', '', '/0/2/59/243', 'F', '', 'admin:sysDictData:remove', 59, false, '', '', 0, '0', '1', 1, 1, '2020-04-11 15:52:48.000', '2021-06-17 11:48:40.703', NULL);
INSERT INTO sys_menu VALUES (244, '', '查询参数', 'app-group-fill', '', '/0/2/62/244', 'F', '', 'admin:sysConfig:query', 62, false, '', '', 0, '0', '1', 1, 1, '2020-04-11 15:52:48.000', '2021-06-17 11:48:40.703', NULL);
INSERT INTO sys_menu VALUES (245, '', '新增参数', 'app-group-fill', '', '/0/2/62/245', 'F', '', 'admin:sysConfig:add', 62, false, '', '', 0, '0', '1', 1, 1, '2020-04-11 15:52:48.000', '2021-06-17 11:48:40.703', NULL);
INSERT INTO sys_menu VALUES (246, '', '修改参数', 'app-group-fill', '', '/0/2/62/246', 'F', '', 'admin:sysConfig:edit', 62, false, '', '', 0, '0', '1', 1, 1, '2020-04-11 15:52:48.000', '2021-06-17 11:48:40.703', NULL);
INSERT INTO sys_menu VALUES (247, '', '删除参数', 'app-group-fill', '', '/0/2/62/247', 'F', '', 'admin:sysConfig:remove', 62, false, '', '', 0, '0', '1', 1, 1, '2020-04-11 15:52:48.000', '2021-06-17 11:48:40.703', NULL);
INSERT INTO sys_menu VALUES (248, '', '查询登录日志', 'app-group-fill', '', '/0/2/211/212/248', 'F', '', 'admin:sysLoginLog:query', 212, false, '', '', 0, '0', '1', 1, 1, '2020-04-11 15:52:48.000', '2021-06-17 11:48:40.703', NULL);
INSERT INTO sys_menu VALUES (249, '', '删除登录日志', 'app-group-fill', '', '/0/2/211/212/249', 'F', '', 'admin:sysLoginLog:remove', 212, false, '', '', 0, '0', '1', 1, 1, '2020-04-11 15:52:48.000', '2021-06-17 11:48:40.703', NULL);
INSERT INTO sys_menu VALUES (250, '', '查询操作日志', 'app-group-fill', '', '/0/2/211/216/250', 'F', '', 'admin:sysOperLog:query', 216, false, '', '', 0, '0', '1', 1, 1, '2020-04-11 15:52:48.000', '2021-06-17 11:48:40.703', NULL);
INSERT INTO sys_menu VALUES (251, '', '删除操作日志', 'app-group-fill', '', '/0/2/211/216/251', 'F', '', 'admin:sysOperLog:remove', 216, false, '', '', 0, '0', '1', 1, 1, '2020-04-11 15:52:48.000', '2021-06-17 11:48:40.703', NULL);
INSERT INTO sys_menu VALUES (261, 'Gen', '代码生成', 'code', '/dev-tools/gen', '/0/60/261', 'C', '', '', 60, false, '', '/dev-tools/gen/index', 2, '1', '1', 1, 1, '2020-04-11 15:52:48.000', '2021-06-16 21:26:12.446', NULL);
INSERT INTO sys_menu VALUES (262, 'EditTable', '代码生成修改', 'build', '/dev-tools/editTable', '/0/60/262', 'C', '', '', 60, false, '', '/dev-tools/gen/editTable', 100, '1', '1', 1, 1, '2020-04-11 15:52:48.000', '2021-06-16 21:26:12.446', NULL);
INSERT INTO sys_menu VALUES (264, 'Build', '表单构建', 'build', '/dev-tools/build', '/0/60/264', 'C', '', '', 60, false, '', '/dev-tools/build/index', 1, '1', '1', 1, 1, '2020-04-11 15:52:48.000', '2021-06-16 21:26:12.446', NULL);
INSERT INTO sys_menu VALUES (269, 'ServerMonitor', '服务监控', 'druid', '/sys-tools/monitor', '/0/60/269', 'C', '', 'sysTools:serverMonitor:list', 537, false, '', '/sys-tools/monitor', 0, '0', '1', 1, 1, '2020-04-14 00:28:19.000', '2021-06-16 21:26:12.446', NULL);
INSERT INTO sys_menu VALUES (459, 'Schedule', '定时任务', 'time-range', '/schedule', '/0/459', 'M', '无', '', 0, false, '', 'Layout', 20, '0', '1', 1, 1, '2020-08-03 09:17:37.000', '2021-06-05 22:15:03.465', NULL);
INSERT INTO sys_menu VALUES (460, 'ScheduleManage', 'Schedule', 'job', '/schedule/manage', '/0/459/460', 'C', '无', 'job:sysJob:list', 459, false, '', '/schedule/index', 0, '0', '1', 1, 1, '2020-08-03 09:17:37.000', '2021-06-05 22:15:03.465', NULL);
INSERT INTO sys_menu VALUES (461, 'sys_job', '分页获取定时任务', 'app-group-fill', '', '/0/459/460/461', 'F', '无', 'job:sysJob:query', 460, false, '', '', 0, '0', '1', 1, 1, '2020-08-03 09:17:37.000', '2021-06-05 22:15:03.465', NULL);
INSERT INTO sys_menu VALUES (462, 'sys_job', '创建定时任务', 'app-group-fill', '', '/0/459/460/462', 'F', '无', 'job:sysJob:add', 460, false, '', '', 0, '0', '1', 1, 1, '2020-08-03 09:17:37.000', '2021-06-05 22:15:03.465', NULL);
INSERT INTO sys_menu VALUES (463, 'sys_job', '修改定时任务', 'app-group-fill', '', '/0/459/460/463', 'F', '无', 'job:sysJob:edit', 460, false, '', '', 0, '0', '1', 1, 1, '2020-08-03 09:17:37.000', '2021-06-05 22:15:03.465', NULL);
INSERT INTO sys_menu VALUES (464, 'sys_job', '删除定时任务', 'app-group-fill', '', '/0/459/460/464', 'F', '无', 'job:sysJob:remove', 460, false, '', '', 0, '0', '1', 1, 1, '2020-08-03 09:17:37.000', '2021-06-05 22:15:03.465', NULL);
INSERT INTO sys_menu VALUES (471, 'JobLog', '日志', 'bug', '/schedule/log', '/0/459/471', 'C', '', '', 459, false, '', '/schedule/log', 0, '1', '1', 1, 1, '2020-08-05 21:24:46.000', '2021-06-05 22:15:03.465', NULL);
INSERT INTO sys_menu VALUES (528, 'SysApiManage', '接口管理', 'api-doc', '/admin/sys-api', '/0/527/528', 'C', '无', 'admin:sysApi:list', 2, false, '', '/admin/sys-api/index', 0, '0', '0', 0, 1, '2021-05-20 22:08:44.526', '2021-06-17 11:48:40.703', NULL);
INSERT INTO sys_menu VALUES (529, '', '查询接口', 'app-group-fill', '', '/0/527/528/529', 'F', '无', 'admin:sysApi:query', 528, false, '', '', 40, '0', '0', 0, 1, '2021-05-20 22:08:44.526', '2021-06-17 11:48:40.703', NULL);
INSERT INTO sys_menu VALUES (531, '', '修改接口', 'app-group-fill', '', '/0/527/528/531', 'F', '无', 'admin:sysApi:edit', 528, false, '', '', 30, '0', '0', 0, 1, '2021-05-20 22:08:44.526', '2021-06-17 11:48:40.703', NULL);
INSERT INTO sys_menu VALUES (537, 'SysTools', '系统工具', 'system-tools', '/sys-tools', '', 'M', '', '', 0, false, '', 'Layout', 30, '0', '1', 1, 1, '2021-05-21 11:13:32.166', '2021-06-16 21:26:12.446', NULL);
INSERT INTO sys_menu VALUES (540, 'SysConfigSet', '参数设置', 'system-tools', '/admin/sys-config/set', '', 'C', '', 'admin:sysConfigSet:list', 2, false, '', '/admin/sys-config/set', 0, '0', '1', 1, 1, '2021-05-25 16:06:52.560', '2021-06-17 11:48:40.703', NULL);
INSERT INTO sys_menu VALUES (542, '', '修改', 'upload', '', '', 'F', '', 'admin:sysConfigSet:update', 540, false, '', '', 0, '0', '1', 1, 1, '2021-06-13 11:45:48.670', '2021-06-17 11:48:40.703', NULL);
INSERT INTO sys_menu_api_rule VALUES (216, 6);
INSERT INTO sys_menu_api_rule VALUES (250, 6);
INSERT INTO sys_menu_api_rule VALUES (58, 21);
INSERT INTO sys_menu_api_rule VALUES (236, 21);
INSERT INTO sys_menu_api_rule VALUES (238, 23);
INSERT INTO sys_menu_api_rule VALUES (59, 24);
INSERT INTO sys_menu_api_rule VALUES (240, 24);
INSERT INTO sys_menu_api_rule VALUES (242, 25);
INSERT INTO sys_menu_api_rule VALUES (58, 26);
INSERT INTO sys_menu_api_rule VALUES (236, 26);
INSERT INTO sys_menu_api_rule VALUES (56, 27);
INSERT INTO sys_menu_api_rule VALUES (228, 27);
INSERT INTO sys_menu_api_rule VALUES (230, 28);
INSERT INTO sys_menu_api_rule VALUES (226, 29);
INSERT INTO sys_menu_api_rule VALUES (51, 39);
INSERT INTO sys_menu_api_rule VALUES (51, 135);
INSERT INTO sys_menu_api_rule VALUES (222, 39);
INSERT INTO sys_menu_api_rule VALUES (221, 41);
INSERT INTO sys_menu_api_rule VALUES (52, 44);
INSERT INTO sys_menu_api_rule VALUES (225, 44);
INSERT INTO sys_menu_api_rule VALUES (226, 45);
INSERT INTO sys_menu_api_rule VALUES (226, 46);
INSERT INTO sys_menu_api_rule VALUES (226, 47);
INSERT INTO sys_menu_api_rule VALUES (62, 53);
INSERT INTO sys_menu_api_rule VALUES (244, 53);
INSERT INTO sys_menu_api_rule VALUES (246, 54);
INSERT INTO sys_menu_api_rule VALUES (57, 59);
INSERT INTO sys_menu_api_rule VALUES (232, 59);
INSERT INTO sys_menu_api_rule VALUES (234, 60);
INSERT INTO sys_menu_api_rule VALUES (241, 80);
INSERT INTO sys_menu_api_rule VALUES (237, 81);
INSERT INTO sys_menu_api_rule VALUES (229, 82);
INSERT INTO sys_menu_api_rule VALUES (245, 87);
INSERT INTO sys_menu_api_rule VALUES (220, 88);
INSERT INTO sys_menu_api_rule VALUES (233, 89);
INSERT INTO sys_menu_api_rule VALUES (224, 90);
INSERT INTO sys_menu_api_rule VALUES (531, 92);
INSERT INTO sys_menu_api_rule VALUES (242, 101);
INSERT INTO sys_menu_api_rule VALUES (238, 102);
INSERT INTO sys_menu_api_rule VALUES (230, 103);
INSERT INTO sys_menu_api_rule VALUES (226, 106);
INSERT INTO sys_menu_api_rule VALUES (226, 107);
INSERT INTO sys_menu_api_rule VALUES (246, 108);
INSERT INTO sys_menu_api_rule VALUES (221, 109);
INSERT INTO sys_menu_api_rule VALUES (234, 110);
INSERT INTO sys_menu_api_rule VALUES (249, 114);
INSERT INTO sys_menu_api_rule VALUES (251, 115);
INSERT INTO sys_menu_api_rule VALUES (243, 120);
INSERT INTO sys_menu_api_rule VALUES (239, 121);
INSERT INTO sys_menu_api_rule VALUES (231, 122);
INSERT INTO sys_menu_api_rule VALUES (247, 125);
INSERT INTO sys_menu_api_rule VALUES (223, 126);
INSERT INTO sys_menu_api_rule VALUES (235, 127);
INSERT INTO sys_menu_api_rule VALUES (227, 128);
INSERT INTO sys_menu_api_rule VALUES (528, 135);
INSERT INTO sys_menu_api_rule VALUES (529, 135);
INSERT INTO sys_menu_api_rule VALUES (531, 136);
INSERT INTO sys_menu_api_rule VALUES (212, 137);
INSERT INTO sys_menu_api_rule VALUES (248, 137);
INSERT INTO sys_menu_api_rule VALUES (542, 139);
INSERT INTO sys_menu_api_rule VALUES (540, 140);
INSERT INTO sys_menu_api_rule VALUES (3, 141);
INSERT INTO sys_menu_api_rule VALUES (44, 141);
INSERT INTO sys_menu_api_rule VALUES (45, 142);
INSERT INTO sys_menu_api_rule VALUES (43, 150);
INSERT INTO sys_menu_api_rule VALUES (45, 151);
INSERT INTO sys_menu_api_rule VALUES (46, 156);
INSERT INTO sys_post VALUES (1, '首席执行官', 'CEO', 0, '2','首席执行官', 1, 1, '2021-05-13 19:56:37.913', '2021-05-13 19:56:37.913', NULL);
INSERT INTO sys_post VALUES (2, '首席技术执行官', 'CTO', 2, '2','首席技术执行官', 1, 1,'2021-05-13 19:56:37.913', '2021-05-13 19:56:37.913', NULL);
INSERT INTO sys_post VALUES (3, '首席运营官', 'COO', 3, '2','测试工程师', 1, 1,'2021-05-13 19:56:37.913', '2021-05-13 19:56:37.913', NULL);
INSERT INTO sys_role VALUES (1, '系统管理员', '2', 'admin', 1, '', '', true, '1', 1, 1, '2021-05-13 19:56:37.913', '2021-05-13 19:56:37.913', NULL);
INSERT INTO sys_user VALUES (1, 'admin', '$2a$10$/Glr4g9Svr6O0kvjsRJCXu3f0W8/dsP3XZyVNi1019ratWpSPMyw.', 'zhangwj', '13818888888', 1, '', '', '1', '1@qq.com', 1, 1, '', '2', 1, 1, '2021-05-13 19:56:37.914', '2021-05-13 19:56:40.205', NULL);
-- 数据完成 ;

-- ============================================================
-- 大件垃圾清运留痕系统 业务表 + 品类字典（基线 V1.1.0 第 6 节）
-- 命名：biz_ 前缀；坐标系 GCJ-02；无居民个人信息字段
-- 已删除字段：distance_to_*、is_abnormal、分项重量
-- ============================================================

-- 回收单（一趟车一张）
CREATE TABLE IF NOT EXISTS biz_order (
  id            bigint       NOT NULL AUTO_INCREMENT COMMENT '主键',
  order_no      varchar(32)  NOT NULL COMMENT '回收单号，如 GD202611270001',
  staff_id      bigint       NOT NULL COMMENT '回收人员用户ID（sys_user.user_id）',
  status        tinyint      NOT NULL DEFAULT 10 COMMENT '状态：10待装车 20回收中 30已回场 90已取消',
  source        tinyint      NOT NULL COMMENT '来源：1物业 2街道 3公司计划 4回收员自建',
  vehicle_id    bigint                DEFAULT NULL COMMENT '车辆ID biz_vehicle.id',
  plate_no_snapshot varchar(32)       DEFAULT NULL COMMENT '车牌号快照',
  tare_weight_snapshot decimal(12,3)  DEFAULT NULL COMMENT '车辆自重快照(kg)',
  gross_weight  decimal(12,3)         DEFAULT NULL COMMENT '总毛重(kg)',
  net_weight    decimal(12,3)         DEFAULT NULL COMMENT '货物净重(kg)',
  plan_address  varchar(512)          DEFAULT NULL COMMENT '计划小区地址（可选）',
  plan_lng      decimal(10,7)         DEFAULT NULL COMMENT '计划点经度 GCJ-02（可选）',
  plan_lat      decimal(10,7)         DEFAULT NULL COMMENT '计划点纬度 GCJ-02（可选）',
  appoint_time  datetime(3)           DEFAULT NULL COMMENT '计划回收时间（可选）',
  goods_desc    varchar(1000)         DEFAULT NULL COMMENT '货物描述（录入/自动拼接）',
  total_weight  decimal(12,3)         DEFAULT NULL COMMENT '货物净重kg（=gross_weight-tare_weight_snapshot；历史单原值）',
  remark        varchar(500)          DEFAULT NULL COMMENT '备注',
  images        varchar(2000)         DEFAULT NULL COMMENT '现场图片URL JSON数组',
  create_by     bigint                DEFAULT NULL,
  update_by     bigint                DEFAULT NULL,
  created_at    datetime(3)           DEFAULT CURRENT_TIMESTAMP(3),
  updated_at    datetime(3)           DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at    bigint       NOT NULL DEFAULT 0 COMMENT '软删标记（go-admin 约定）',
  province_id   varchar(32)           DEFAULT NULL COMMENT '省份ID biz_region.id',
  city_id       varchar(32)           DEFAULT NULL COMMENT '城市ID biz_region.id',
  county_id     varchar(32)           DEFAULT NULL COMMENT '区县ID biz_region.id',
  town_id       varchar(32)           DEFAULT NULL COMMENT '乡镇ID biz_region.id',
  region_name   varchar(256)          DEFAULT NULL COMMENT '区域全称（省市区乡）冗余',
  PRIMARY KEY (id),
  UNIQUE KEY uk_order_no (order_no),
  KEY idx_staff_status (staff_id, status, deleted_at),
  KEY idx_biz_order_vehicle (vehicle_id),
  KEY idx_created (created_at),
  KEY idx_region (county_id, town_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='回收单（趟）';

-- 车辆档案（全公司共享，只增不改）
CREATE TABLE IF NOT EXISTS biz_vehicle (
  id            bigint       NOT NULL AUTO_INCREMENT,
  plate_no      varchar(32)  NOT NULL COMMENT '车牌号',
  tare_weight   decimal(12,3) NOT NULL COMMENT '车辆自重(kg)',
  photos        json                  DEFAULT NULL COMMENT '车辆照片(最多2张)',
  status        tinyint      NOT NULL DEFAULT 1 COMMENT '1启用 0停用',
  remark        varchar(255) NOT NULL DEFAULT '' COMMENT '备注',
  create_by     bigint                DEFAULT NULL,
  update_by     bigint                DEFAULT NULL,
  created_at    datetime(3)           DEFAULT CURRENT_TIMESTAMP(3),
  updated_at    datetime(3)           DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at    bigint       NOT NULL DEFAULT 0,
  PRIMARY KEY (id),
  UNIQUE KEY uk_biz_vehicle_plate_no (plate_no, deleted_at),
  KEY idx_biz_vehicle_deleted_at (deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='车辆档案';

-- 装车打卡记录（每小区一条）
CREATE TABLE IF NOT EXISTS biz_order_load_record (
  id           bigint        NOT NULL AUTO_INCREMENT,
  order_id     bigint        NOT NULL COMMENT 'biz_order.id',
  point_seq    int           NOT NULL COMMENT '点位序号，同单内自增',
  photos       json                   DEFAULT NULL COMMENT '照片URL数组 JSON',
  lng          decimal(10,7)          DEFAULT NULL COMMENT '经度 GCJ-02',
  lat          decimal(10,7)          DEFAULT NULL COMMENT '纬度 GCJ-02',
  accuracy     float                  DEFAULT NULL COMMENT '定位精度（米）',
  address      varchar(512)           DEFAULT NULL COMMENT '逆编码地址；失败可为空',
  district     varchar(128)           DEFAULT NULL COMMENT '区县（逆编码附带，可选）',
  adcode       varchar(16)            DEFAULT NULL COMMENT '行政区划码（可选）',
  client_time  datetime(3)            DEFAULT NULL COMMENT '客户端拍照时间',
  server_time  datetime(3)   NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '服务端落库时间',
  data_source  tinyint       NOT NULL DEFAULT 2 COMMENT '1后台补录 2回收人员打卡',
  remark       varchar(500)           DEFAULT NULL,
  station_id   bigint                 DEFAULT NULL COMMENT '打卡选中的站点ID biz_community.id',
  station_name varchar(128)           DEFAULT NULL COMMENT '打卡选中的站点名（后端按 id 回查）',
  create_by    bigint                 DEFAULT NULL,
  update_by    bigint                 DEFAULT NULL,
  created_at   datetime(3)            DEFAULT CURRENT_TIMESTAMP(3),
  updated_at   datetime(3)            DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at   bigint        NOT NULL DEFAULT 0,
  PRIMARY KEY (id),
  KEY idx_order_seq (order_id, point_seq, deleted_at),
  KEY idx_district (district, created_at),
  KEY idx_server_time (server_time)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='装车点位打卡记录';

-- 回场结算记录（一单一棵）
CREATE TABLE IF NOT EXISTS biz_order_settle_record (
  id           bigint        NOT NULL AUTO_INCREMENT,
  order_id     bigint        NOT NULL COMMENT 'biz_order.id，唯一',
  vehicle_id   bigint                 DEFAULT NULL COMMENT '车辆ID biz_vehicle.id',
  plate_no     varchar(32)            DEFAULT NULL COMMENT '车牌号快照',
  tare_weight  decimal(12,3)          DEFAULT NULL COMMENT '车辆自重(kg)',
  photos       json                   DEFAULT NULL COMMENT '照片URL数组 JSON',
  lng          decimal(10,7)          DEFAULT NULL,
  lat          decimal(10,7)          DEFAULT NULL,
  accuracy     float                  DEFAULT NULL,
  address      varchar(512)           DEFAULT NULL,
  district     varchar(128)           DEFAULT NULL,
  adcode       varchar(16)            DEFAULT NULL,
  total_weight decimal(12,3) NOT NULL COMMENT '货物净重（公斤），3位小数；接口层用字符串传输',
  gross_weight decimal(12,3)          DEFAULT NULL COMMENT '总毛重(kg)',
  net_weight   decimal(12,3)          DEFAULT NULL COMMENT '货物净重(kg)',
  client_time  datetime(3)            DEFAULT NULL,
  server_time  datetime(3)   NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
  data_source  tinyint       NOT NULL DEFAULT 2 COMMENT '1后台补录 2回收人员打卡',
  remark       varchar(500)           DEFAULT NULL,
  create_by    bigint                 DEFAULT NULL,
  update_by    bigint                 DEFAULT NULL,
  created_at   datetime(3)            DEFAULT CURRENT_TIMESTAMP(3),
  updated_at   datetime(3)            DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at   bigint        NOT NULL DEFAULT 0,
  PRIMARY KEY (id),
  UNIQUE KEY uk_order_settle (order_id, deleted_at),
  KEY idx_created (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='回场结算记录';

-- 货物明细（仅装车方向；无 weight 列）
CREATE TABLE IF NOT EXISTS biz_record_goods (
  id           bigint       NOT NULL AUTO_INCREMENT,
  record_type  tinyint      NOT NULL COMMENT '1装车 2回场（实际仅产生1）',
  record_id    bigint       NOT NULL COMMENT '对应 load_record.id',
  goods_name   varchar(128) NOT NULL COMMENT '货品名，必填',
  category_id  bigint                DEFAULT NULL COMMENT '品类字典ID（sys_dict_data.dict_code），可选',
  create_by    bigint                DEFAULT NULL,
  update_by    bigint                DEFAULT NULL,
  created_at   datetime(3)           DEFAULT CURRENT_TIMESTAMP(3),
  updated_at   datetime(3)           DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at   bigint       NOT NULL DEFAULT 0,
  PRIMARY KEY (id),
  KEY idx_record (record_type, record_id, deleted_at),
  KEY idx_goods_name (goods_name)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='打卡货物明细（无重量）';

-- 品类字典初始化（dict_code 与 dict_value 一致，前端下拉 value 与 category_id 存储统一）
INSERT INTO sys_dict_type
  (dict_id, dict_name, dict_type, status, remark, create_by, update_by, created_at, updated_at, deleted_at)
VALUES
  (1001, '货物品类', 'goods_category', 2, '大件垃圾清运货物品类', 1, 1, NOW(3), NOW(3), NULL)
ON DUPLICATE KEY UPDATE dict_name = VALUES(dict_name), status = 2, deleted_at = NULL;

INSERT INTO sys_dict_data
  (dict_code, dict_sort, dict_label, dict_value, dict_type, is_default, status, remark, create_by, update_by, created_at, updated_at, deleted_at)
VALUES
  (1001, 1, '旧家具',   '1001', 'goods_category', 'N', 2, '旧家具',   1, 1, NOW(3), NOW(3), NULL),
  (1002, 2, '家用电器', '1002', 'goods_category', 'N', 2, '家用电器', 1, 1, NOW(3), NOW(3), NULL),
  (1003, 3, '装修垃圾', '1003', 'goods_category', 'N', 2, '装修垃圾', 1, 1, NOW(3), NOW(3), NULL),
  (1004, 4, '金属制品', '1004', 'goods_category', 'N', 2, '金属制品', 1, 1, NOW(3), NOW(3), NULL),
  (1005, 5, '其他',     '1005', 'goods_category', 'N', 2, '其他',     1, 1, NOW(3), NOW(3), NULL)
ON DUPLICATE KEY UPDATE dict_label = VALUES(dict_label), dict_value = VALUES(dict_value),
  dict_sort = VALUES(dict_sort), dict_type = VALUES(dict_type), status = 2, deleted_at = NULL;

-- 阶段4：清运业务菜单（台账/回溯/统计；录单与补录为台账页内弹窗）
-- 阶段4 清理：阶段1 代码生成器产出的 4 组占位 CRUD 菜单（9005~9028）已移除，由台账/补录/回溯/统计替代
INSERT INTO sys_menu VALUES (9029, 'Biz', '清运业务', 'truck', '/biz', '/9029', 'M', '无', '', 0, false, '', 'Layout', 60, '0', '1', 0, 1, NOW(3), NOW(3), NULL);
INSERT INTO sys_menu VALUES (9030, 'BizOrderLedgerManage', '回收单列表', 'peoples', '/biz/order', '/9029/9030', 'C', '无', 'admin:bizOrder:list', 9029, false, '', '/biz/order/index', 10, '0', '1', 0, 1, NOW(3), NOW(3), NULL);
INSERT INTO sys_menu VALUES (9031, 'BizTraceManage', '回收明细', 'tree-table', '/biz/trace', '/9029/9031', 'C', '无', 'admin:bizOrder:query', 9029, false, '', '/biz/trace/index', 20, '0', '1', 0, 1, NOW(3), NOW(3), NULL);
INSERT INTO sys_menu VALUES (9032, 'BizStatManage', '清运统计', 'chart', '/biz/stat', '/9029/9032', 'C', '无', 'admin:bizStat:query', 9029, false, '', '/biz/stat/index', 30, '0', '1', 0, 1, NOW(3), NOW(3), NULL);
INSERT INTO sys_menu VALUES (9033, '', '查询回收单', 'app-group-fill', '', '/9029/9030/9033', 'F', 'GET', 'admin:bizOrder:query', 9030, false, '', '', 10, '0', '1', 0, 1, NOW(3), NOW(3), NULL);
INSERT INTO sys_menu VALUES (9034, '', '后台录单', 'app-group-fill', '', '/9029/9030/9034', 'F', 'POST', 'admin:bizOrder:add', 9030, false, '', '', 20, '0', '1', 0, 1, NOW(3), NOW(3), NULL);


-- 阶段5 补漏：清运业务 6 个菜单此前只建了 sys_menu，没写 sys_role_menu 绑定。
-- admin 角色在 getByRoleName 里是特判直返全部菜单，所以问题被掩盖；
-- 一旦新建运营类角色，侧边栏就不会出现「清运业务」。此处按角色 1 显式绑定，可重复执行。
INSERT IGNORE INTO sys_role_menu (role_id, menu_id) VALUES (1, 9029);
INSERT IGNORE INTO sys_role_menu (role_id, menu_id) VALUES (1, 9030);
INSERT IGNORE INTO sys_role_menu (role_id, menu_id) VALUES (1, 9031);
INSERT IGNORE INTO sys_role_menu (role_id, menu_id) VALUES (1, 9032);
INSERT IGNORE INTO sys_role_menu (role_id, menu_id) VALUES (1, 9033);
INSERT IGNORE INTO sys_role_menu (role_id, menu_id) VALUES (1, 9034);

-- ============================================================
-- 站点设置（小区档案 + 回收人员维护）· 阶段 5 追加
-- 回收人员不另建表：就是 sys_user 中 role_id 指向 role_key='recycler' 的账号。
-- 本段用显式列名 + INSERT IGNORE，可重复执行。
--
-- 注意：本文件其余 INSERT 是无列名写法（历史格式），与当前 schema 的列数
-- 并不完全一致（例如 sys_api 现有 12 列、历史语句是 11 个值）。重建库应
-- 先跑 `go-admin migrate` 建表与框架种子，再执行本文件，遇到列数报错按
-- 实际列补齐即可；不要指望本文件单独重建整个库。
-- ============================================================
CREATE TABLE IF NOT EXISTS biz_community (
  id            bigint       NOT NULL AUTO_INCREMENT COMMENT '主键',
  name          varchar(128) NOT NULL COMMENT '站点名称',
  type          tinyint      NOT NULL DEFAULT 3 COMMENT '1流动回收站 2分拣站 3回收站',
  code          varchar(64)           DEFAULT NULL COMMENT '站点编号',
  province_id   varchar(32)           DEFAULT NULL COMMENT '省份ID',
  city_id       varchar(32)           DEFAULT NULL COMMENT '城市ID',
  county_id     varchar(32)           DEFAULT NULL COMMENT '区县ID',
  town_id       varchar(32)           DEFAULT NULL COMMENT '乡镇ID',
  province_name varchar(128)          DEFAULT NULL COMMENT '省份名',
  city_name     varchar(128)          DEFAULT NULL COMMENT '城市名',
  county_name   varchar(128)          DEFAULT NULL COMMENT '区县名',
  town_name     varchar(128)          DEFAULT NULL COMMENT '乡镇名',
  region        varchar(512)          DEFAULT NULL COMMENT '区域全称',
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
  KEY idx_district (district, deleted_at),
  KEY idx_region_ids (province_id, city_id, county_id, town_id, deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='站点档案';

INSERT IGNORE INTO sys_api (id, handle, title, path, type, action) VALUES
(9040, 'go-admin/common/actions.Index[BizCommunity]',   '小区列表',   '/api/v1/biz-community',         'SYS', 'GET'),
(9041, 'go-admin/common/actions.View[BizCommunity]',    '小区详情',   '/api/v1/biz-community/:id',     'SYS', 'GET'),
(9042, 'go-admin/common/actions.Create[BizCommunity]',  '小区新增',   '/api/v1/biz-community',         'SYS', 'POST'),
(9043, 'go-admin/common/actions.Update[BizCommunity]',  '小区修改',   '/api/v1/biz-community/:id',     'SYS', 'PUT'),
(9044, 'go-admin/common/actions.Delete[BizCommunity]',  '小区删除',   '/api/v1/biz-community',         'SYS', 'DELETE'),
(9045, 'go-admin/app/biz/apis.AdminCommunityApi.Options', '小区下拉', '/api/v1/biz-community/options', 'SYS', 'GET'),
(9046, 'go-admin/app/biz/apis.AdminStaffApi.GetPage',   '员工列表',   '/api/v1/biz-staff',             'SYS', 'GET'),
(9047, 'go-admin/app/biz/apis.AdminStaffApi.Get',       '员工详情',   '/api/v1/biz-staff/:id',         'SYS', 'GET'),
(9048, 'go-admin/app/biz/apis.AdminStaffApi.Insert',    '员工新增',   '/api/v1/biz-staff',             'SYS', 'POST'),
(9049, 'go-admin/app/biz/apis.AdminStaffApi.Update',    '员工修改',   '/api/v1/biz-staff/:id',         'SYS', 'PUT'),
(9050, 'go-admin/app/biz/apis.AdminStaffApi.Remove',    '员工删除',   '/api/v1/biz-staff/:id',         'SYS', 'DELETE');

INSERT IGNORE INTO sys_menu (menu_id, menu_name, title, icon, path, paths, menu_type, action, permission, parent_id, no_cache, breadcrumb, component, sort, visible, is_frame, create_by, update_by, created_at, updated_at) VALUES
(9035, 'BizSetting', '站点设置', 'setting', '/biz/setting', '/9029/9035', 'C', '无', 'admin:bizSetting:list', 9029, false, '', '/biz/setting/index', 40, '0', '1', 0, 1, NOW(3), NOW(3)),
(9036, 'BizCommunityAdd', '小区维护', 'app-group-fill', '', '/9029/9035/9036', 'F', 'POST', 'admin:bizCommunity:add', 9035, false, '', '', 10, '0', '1', 0, 1, NOW(3), NOW(3)),
(9037, 'BizCommunityRemove', '小区删除', 'app-group-fill', '', '/9029/9035/9037', 'F', 'DELETE', 'admin:bizCommunity:remove', 9035, false, '', '', 20, '0', '1', 0, 1, NOW(3), NOW(3));

INSERT IGNORE INTO sys_menu_api_rule (sys_menu_menu_id, sys_api_id) VALUES
(9035, 9040), (9035, 9041), (9035, 9042), (9035, 9043), (9035, 9044), (9035, 9045),
(9036, 9042), (9036, 9043),
(9037, 9044);

INSERT IGNORE INTO sys_role_menu (role_id, menu_id) VALUES
(1, 9035), (1, 9036), (1, 9037);

-- ---------------------------------------------------------------- 站点管理：区域字典（2026-11-30 追加）
-- 四级联动下拉用；数据手工维护，不依赖外部 address 接口。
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

INSERT IGNORE INTO biz_region (id, parent_id, level, name, sort, status, create_by, update_by) VALUES
(1, 0, 1, '上海市', 1, 1, 0, 1),
(2, 1, 2, '市辖区', 1, 1, 0, 1),
(3, 2, 3, '奉贤区', 1, 1, 0, 1),
(4, 3, 4, '奉城镇', 1, 1, 0, 1),
(5, 0, 1, '浙江省', 2, 1, 0, 1),
(6, 5, 2, '杭州市', 1, 1, 0, 1),
(7, 6, 3, '西湖区', 1, 1, 0, 1),
(8, 7, 4, '文新街道', 1, 1, 0, 1);

INSERT IGNORE INTO sys_api (id, handle, title, path, type, action) VALUES
(9051, 'go-admin/app/biz/apis.AdminRegionApi.Options', '区域下拉', '/api/v1/biz-region/options', 'SYS', 'GET');

INSERT IGNORE INTO sys_menu_api_rule (sys_menu_menu_id, sys_api_id) VALUES (9035, 9051);

UPDATE sys_menu SET title = '站点新增' WHERE menu_id = 9036;
UPDATE sys_menu SET title = '站点删除' WHERE menu_id = 9037;

-- ---------------------------------------------------------------- 站点员工（2026-11-30 追加）
-- 员工就是 sys_user 中 role_id 指向 role_key='recycler' 的账号；站点归属放关联表，一人多站点。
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

-- role_key 用 recycler（回收端鉴权按 key 判定），这里只同步显示名。
UPDATE sys_role SET role_name = '回收员' WHERE role_key = 'recycler';

INSERT IGNORE INTO sys_api (id, handle, title, path, type, action) VALUES
(9052, 'go-admin/app/biz/apis.AdminStaffApi.RemoveBatch',  '员工批量删除', '/api/v1/biz-staff',             'SYS', 'DELETE'),
(9053, 'go-admin/app/biz/apis.AdminStaffApi.UpdateStatus', '员工状态切换', '/api/v1/biz-staff/:id/status', 'SYS', 'PUT');

UPDATE sys_api SET title = '员工列表' WHERE id = 9046;
UPDATE sys_api SET title = '员工详情' WHERE id = 9047;
UPDATE sys_api SET title = '员工新增' WHERE id = 9048;
UPDATE sys_api SET title = '员工修改' WHERE id = 9049;
UPDATE sys_api SET title = '员工删除' WHERE id = 9050;

INSERT IGNORE INTO sys_menu
(menu_id, menu_name, title, icon, path, paths, menu_type, action, permission, parent_id,
 no_cache, breadcrumb, component, sort, visible, is_frame, create_by, update_by, created_at, updated_at)
VALUES
(9040, 'BizStaff', '站点员工', 'user', '/biz/staff', '/0/9040', 'C', '无', 'admin:bizStaff:list', 0,
 false, '', '/biz/staff/index', 50, '0', '1', 0, 1, NOW(3), NOW(3)),
(9041, 'BizStaffAdd', '员工新增', 'app-group-fill', '', '/0/9040/9041', 'F', 'POST', 'admin:bizStaff:add', 9040,
 false, '', '', 10, '0', '1', 0, 1, NOW(3), NOW(3)),
(9042, 'BizStaffRemove', '员工删除', 'app-group-fill', '', '/0/9040/9042', 'F', 'DELETE', 'admin:bizStaff:remove', 9040,
 false, '', '', 20, '0', '1', 0, 1, NOW(3), NOW(3));

INSERT IGNORE INTO sys_menu_api_rule (sys_menu_menu_id, sys_api_id) VALUES
(9040, 9046), (9040, 9047), (9040, 9048), (9040, 9049), (9040, 9050), (9040, 9052), (9040, 9053),
(9041, 9048), (9041, 9049),
(9042, 9052);

INSERT IGNORE INTO sys_role_menu (role_id, menu_id) VALUES
(1, 9040), (1, 9041), (1, 9042);

-- ---------------------------------------------------------------- 附近站点接口（2026-11-30 追加）
-- 按经纬度查附近站点，对齐官方接口文档 /address/get_station_by_latlng：
-- 入参 latitude/longitude/distance（String，distance 默认 5000 米），
-- 出参 id/name/type/distance 均为字符串。
-- 后台侧 GET /api/v1/biz-community/nearby 走 Casbin，需要登记 sys_api 并挂到「站点设置」菜单。
INSERT IGNORE INTO sys_api (id, handle, title, path, type, action) VALUES
(9054, 'go-admin/app/biz/apis.AdminCommunityApi.Nearby', '附近站点', '/api/v1/biz-community/nearby', 'SYS', 'GET');

INSERT IGNORE INTO sys_menu_api_rule (sys_menu_menu_id, sys_api_id) VALUES
(9035, 9054);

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
-- ------------------------------------------------------------
-- 以下三张表原先只存在于生产库（手工 CREATE），没有任何迁移或 db.sql 建它们，
-- 干净库 migrate 后缺失。补进基线，新环境一次建全。
-- ------------------------------------------------------------

-- 员工服务区域（区县/乡镇）
CREATE TABLE IF NOT EXISTS biz_staff_region (
  id           bigint       NOT NULL AUTO_INCREMENT COMMENT '主键',
  user_id      bigint       NOT NULL COMMENT 'sys_user.user_id',
  region_id    bigint       NOT NULL COMMENT 'biz_region.id',
  region_level tinyint      NOT NULL COMMENT '3区县 4乡镇（不允许1/2）',
  region_name  varchar(128)          DEFAULT NULL COMMENT '区域名（冗余，展示用）',
  status       tinyint      NOT NULL DEFAULT 1 COMMENT '1启用 0停用',
  create_by    bigint                DEFAULT NULL,
  update_by    bigint                DEFAULT NULL,
  created_at   datetime(3)           DEFAULT CURRENT_TIMESTAMP(3),
  updated_at   datetime(3)           DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at   bigint       NOT NULL DEFAULT 0 COMMENT '软删标记（go-admin 约定）',
  PRIMARY KEY (id),
  UNIQUE KEY uk_user_region (user_id, region_id, deleted_at),
  KEY idx_region (region_id, region_level, deleted_at),
  KEY idx_user (user_id, deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='员工服务区域（区县/乡镇）';

-- 员工编号发放台账：发出的编号永久占用，编号不回收
CREATE TABLE IF NOT EXISTS biz_staff_no_ledger (
  id         bigint      NOT NULL AUTO_INCREMENT COMMENT '主键',
  staff_no   varchar(16) NOT NULL COMMENT '发放过的员工编号',
  user_id    bigint      NOT NULL DEFAULT 0 COMMENT '发放对象 sys_user.user_id；0 表示已占位未绑定',
  action     varchar(16) NOT NULL DEFAULT 'assign' COMMENT 'assign 建号发放 change 改号发放',
  create_by  bigint               DEFAULT NULL,
  update_by  bigint               DEFAULT NULL,
  created_at datetime(3)          DEFAULT CURRENT_TIMESTAMP(3),
  updated_at datetime(3)          DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at bigint      NOT NULL DEFAULT 0 COMMENT '软删标记',
  PRIMARY KEY (id),
  UNIQUE KEY uk_staff_no_ledger (staff_no)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='员工编号发放台账：发出的编号永久占用';

-- 后台登录信任设备（免验证码）
CREATE TABLE IF NOT EXISTS sys_trusted_device (
  id           bigint       NOT NULL AUTO_INCREMENT COMMENT '主键',
  user_id      bigint       NOT NULL COMMENT 'sys_user.user_id',
  token_hash   char(64)     NOT NULL COMMENT 'sha256(明文令牌)，明文只在签发时下发一次',
  user_agent   varchar(255)          DEFAULT NULL COMMENT '签发时的浏览器 UA，便于用户辨认',
  ip           varchar(64)           DEFAULT NULL COMMENT '签发时的客户端 IP',
  last_used_at datetime(3)           DEFAULT NULL COMMENT '最近一次用它免验证码登录的时间',
  expires_at   datetime(3)  NOT NULL COMMENT '过期时间，每次使用滑动续期',
  create_by    bigint                DEFAULT NULL,
  update_by    bigint                DEFAULT NULL,
  created_at   datetime(3)           DEFAULT CURRENT_TIMESTAMP(3),
  updated_at   datetime(3)           DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  deleted_at   bigint       NOT NULL DEFAULT 0 COMMENT '软删标记（go-admin 约定）',
  PRIMARY KEY (id),
  UNIQUE KEY uk_token_hash (token_hash),
  KEY idx_user (user_id, deleted_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='后台登录信任设备（免验证码）';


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
INSERT IGNORE INTO sys_api (id, handle, title, path, type, action) VALUES
(9055, 'go-admin/app/biz/apis.AdminGoodsCategoryApi.Tree',             '货物分类树',   '/api/v1/biz-goods-category/tree',        'SYS', 'GET'),
(9056, 'go-admin/app/biz/apis.AdminGoodsCategoryApi.Insert',          '货物分类新增', '/api/v1/biz-goods-category',              'SYS', 'POST'),
(9057, 'go-admin/app/biz/apis.AdminGoodsCategoryApi.Update',          '货物分类修改', '/api/v1/biz-goods-category/:id',          'SYS', 'PUT'),
(9058, 'go-admin/app/biz/apis.AdminGoodsCategoryApi.Remove',          '货物分类删除', '/api/v1/biz-goods-category',              'SYS', 'DELETE'),
(9059, 'go-admin/app/biz/apis.AdminGoodsCategoryApi.ServiceTypeList',  '服务类型列表', '/api/v1/biz-goods-service-type',          'SYS', 'GET'),
(9060, 'go-admin/app/biz/apis.AdminGoodsCategoryApi.ServiceTypeInsert','服务类型新增', '/api/v1/biz-goods-service-type',          'SYS', 'POST'),
(9061, 'go-admin/app/biz/apis.AdminGoodsCategoryApi.ServiceTypeUpdate','服务类型修改', '/api/v1/biz-goods-service-type/:id',      'SYS', 'PUT'),
(9062, 'go-admin/app/biz/apis.AdminGoodsCategoryApi.ServiceTypeRemove','服务类型删除', '/api/v1/biz-goods-service-type/:id',      'SYS', 'DELETE');

-- 菜单：「分类设置」挂在 Biz 下，与站点设置、回收单台账平级
INSERT IGNORE INTO sys_menu
(menu_id, menu_name, title, icon, path, paths, menu_type, action, permission, parent_id,
 no_cache, breadcrumb, component, sort, visible, is_frame, create_by, update_by, created_at, updated_at)
VALUES
(9043, 'BizCategoryManage', '分类设置', 'tree-table', '/biz/category', '/9029/9043', 'C', '无', 'admin:bizGoodsCategory:list', 9029,
 false, '', '/biz/category/index', 50, '0', '1', 0, 1, NOW(3), NOW(3)),
(9044, 'BizGoodsCategoryAdd', '分类新增', 'app-group-fill', '', '/9029/9043/9044', 'F', 'POST', 'admin:bizGoodsCategory:add', 9043,
 false, '', '', 10, '0', '1', 0, 1, NOW(3), NOW(3)),
(9045, 'BizGoodsCategoryRemove', '分类删除', 'app-group-fill', '', '/9029/9043/9045', 'F', 'DELETE', 'admin:bizGoodsCategory:remove', 9043,
 false, '', '', 20, '0', '1', 0, 1, NOW(3), NOW(3));

INSERT IGNORE INTO sys_menu_api_rule (sys_menu_menu_id, sys_api_id) VALUES
(9043, 9055), (9043, 9056), (9043, 9057), (9043, 9058),
(9043, 9059), (9043, 9060), (9043, 9061), (9043, 9062),
(9044, 9056),
(9045, 9058);

INSERT IGNORE INTO sys_role_menu (role_id, menu_id) VALUES
(1, 9043), (1, 9044), (1, 9045);
