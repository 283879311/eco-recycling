import io, os, shutil

BASE = "/home/hp/go-admin/backend"

def patch(path, pairs):
    with io.open(path, "r", encoding="utf-8") as f:
        src = f.read()
    bak = path + ".bak-20261202-2300"
    if not os.path.exists(bak):
        shutil.copy2(path, bak)
    for old, new in pairs:
        if src.count(old) != 1:
            print("ABORT %s: anchor matched %d times:\n%s" % (path, src.count(old), old[:120]))
            raise SystemExit(1)
        src = src.replace(old, new)
    with io.open(path, "w", encoding="utf-8", newline="\n") as f:
        f.write(src)
    print("patched " + path + " (backup: " + os.path.basename(bak) + ")")

# ---------- DTO ----------
patch(BASE + "/app/biz/dto/staff_dto.go", [
    (
        '\tUsername string `json:"username" comment:"登录账号"`\n',
        '\tUsername string `json:"username" comment:"登录账号；与员工编号合并，留空则由系统分配的编号回填"`\n'
        '\tStaffNo  string `json:"staffNo" comment:"员工编号；编辑时可改，改后同步为登录账号"`\n',
    ),
])

# ---------- Service ----------
patch(BASE + "/app/biz/service/staff_service.go", [
    # Insert：账号不再必填
    (
        '\tusername := strings.TrimSpace(c.Username)\n'
        '\tif username == "" {\n'
        '\t\treturn nil, bizErr(StaffRuleCode, "登录账号不能为空")\n'
        '\t}\n',
        '\tusername := strings.TrimSpace(c.Username)\n'
        '\t// 账号与编号已合并：留空表示「用系统分配的编号当登录账号」，\n'
        '\t// 后台新建员工不必再另想一个用户名。\n'
        '\tif validStaffNo(username) {\n'
        '\t\treturn nil, bizErr(StaffRuleCode, "登录账号不能填员工编号，编号由系统分配")\n'
        '\t}\n',
    ),
    # Insert：建号包进事务（台账占位与建号同生共死）
    (
        '\tif err := createWithStaffNo(e.Orm, &user); err != nil {\n'
        '\t\te.Log.Errorf("create staff error: %s", err)\n'
        '\t\treturn nil, err\n'
        '\t}\n',
        '\t// 编号占位与建号必须同生共死：台账插入成功但账号失败会白吃掉一个号。\n'
        '\tif err := e.Orm.Transaction(func(tx *gorm.DB) error {\n'
        '\t\treturn createWithStaffNo(tx, &user)\n'
        '\t}); err != nil {\n'
        '\t\te.Log.Errorf("create staff error: %s", err)\n'
        '\t\treturn nil, err\n'
        '\t}\n',
    ),
    # Update：支持改编号（改号 = 改登录账号）
    (
        '\tif err := e.Orm.Model(&adminModels.SysUser{}).Where("user_id = ?", id).Updates(updates).Error; err != nil {\n'
        '\t\te.Log.Errorf("update staff %d error: %s", id, err)\n'
        '\t\treturn err\n'
        '\t}\n'
        '\n'
        '\treturn e.replaceStations(id, c.StationIds)\n',
        '\t// 员工编号可改：与登录账号合并后，改编号等于改登录账号。\n'
        '\t// 旧编号留在台账里永久占用，不会再发给下一个人。\n'
        '\tif no := normalizeStaffNo(c.StaffNo); no != "" && no != user.StaffNo {\n'
        '\t\tif !validStaffNo(no) {\n'
        '\t\t\treturn bizErr(StaffRuleCode, "员工编号格式应为 YG+数字，例如 YG001")\n'
        '\t\t}\n'
        '\t\tif err := assertStaffNoAvailable(e.Orm, no, id); err != nil {\n'
        '\t\t\treturn err\n'
        '\t\t}\n'
        '\t\tupdates["staff_no"] = no\n'
        '\t\t// 微信账号的 username 存的是 openid，不能动；其它账号同步成新编号，\n'
        '\t\t// 保持「编号即账号」这一个概念。\n'
        '\t\tif strings.TrimSpace(user.WxOpenid) == "" {\n'
        '\t\t\tupdates["username"] = no\n'
        '\t\t}\n'
        '\t}\n'
        '\n'
        '\tif err := e.Orm.Transaction(func(tx *gorm.DB) error {\n'
        '\t\tif err := tx.Model(&adminModels.SysUser{}).Where("user_id = ?", id).Updates(updates).Error; err != nil {\n'
        '\t\t\treturn err\n'
        '\t\t}\n'
        '\t\tif no, ok := updates["staff_no"].(string); ok {\n'
        '\t\t\treturn reserveStaffNo(tx, no, id, staffNoLedgerChange)\n'
        '\t\t}\n'
        '\t\treturn nil\n'
        '\t}); err != nil {\n'
        '\t\te.Log.Errorf("update staff %d error: %s", id, err)\n'
        '\t\treturn err\n'
        '\t}\n'
        '\n'
        '\treturn e.replaceStations(id, c.StationIds)\n',
    ),
])
