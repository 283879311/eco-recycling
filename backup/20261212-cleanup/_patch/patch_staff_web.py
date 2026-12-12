import io, os, shutil

BASE = "/home/hp/go-admin/web/src"

def patch(path, pairs, tag):
    with io.open(path, "r", encoding="utf-8") as f:
        src = f.read()
    bak = path + ".bak-20261202-2315"
    if not os.path.exists(bak):
        shutil.copy2(path, bak)
    for old, new in pairs:
        n = src.count(old)
        if n != 1:
            print("ABORT %s [%s]: anchor matched %d times:\n---\n%s\n---" % (path, tag, n, old[:200]))
            raise SystemExit(1)
        src = src.replace(old, new)
    with io.open(path, "w", encoding="utf-8", newline="\n") as f:
        f.write(src)
    print("patched %s (%s)" % (path.split("/src/")[-1], tag))

# ============ api/bizSetting.ts ============
patch(BASE + "/api/bizSetting.ts", [
    (
        "export interface StaffForm {\n  username?: string\n",
        "export interface StaffForm {\n"
        "  /** 员工编号：与登录账号合并，编辑时可改；留空表示由系统分配 */\n"
        "  staffNo?: string\n"
        "  username?: string\n",
    ),
], "StaffForm.staffNo")

VUE = BASE + "/views/biz/staff/index.vue"

patch(VUE, [
    # 1. 列表：删掉「登录账号」列（编号即账号，两列同值没意义）
    (
        '    <!--\n'
        '      微信注册的账号名是「wx_ + 完整 openid」，31 个字符会把整列铺满，\n'
        '      把姓名和手机号挤到看不见。列表里截断，悬浮看全名。\n'
        '    -->\n'
        '    <el-table-column :label="$t(\'biz.staff.username\')" min-width="140">\n'
        '      <template #default="{ row }">\n'
        '        <el-tooltip\n'
        '          :content="row.username || \'-\'"\n'
        '          :disabled="!isLongAccount(row.username)"\n'
        '          placement="top"\n'
        '        >\n'
        '          <span>{{ shortAccount(row.username) }}</span>\n'
        '        </el-tooltip>\n'
        '      </template>\n'
        '    </el-table-column>\n',
        '',
    ),
    # 2. 表单：登录账号 -> 员工编号（新增只提示自动分配，编辑可改）
    (
        '        <el-col :span="12">\n'
        '          <el-form-item :label="$t(\'biz.staff.username\')" prop="username">\n'
        '            <el-input\n'
        '              v-model="form.model.username"\n'
        '              :disabled="form.isEdit"\n'
        '              :placeholder="$t(\'biz.staff.usernamePlaceholder\')"\n'
        '            />\n'
        '          </el-form-item>\n'
        '        </el-col>\n',
        '        <el-col :span="12">\n'
        '          <el-form-item :label="$t(\'biz.staff.staffNo\')" prop="staffNo">\n'
        '            <!-- 编号即登录账号：新增时由后端分配，编辑时可改 -->\n'
        '            <el-input\n'
        '              v-if="form.isEdit"\n'
        '              v-model="form.model.staffNo"\n'
        '              :placeholder="$t(\'biz.staff.staffNoPlaceholder\')"\n'
        '            />\n'
        '            <div v-else class="staff-no-auto">{{ $t(\'biz.staff.staffNoAuto\') }}</div>\n'
        '          </el-form-item>\n'
        '        </el-col>\n',
    ),
    # 3. 表单模型加 staffNo
    (
        'interface StaffFormModel {\n  userId?: number\n  username: string\n',
        'interface StaffFormModel {\n  userId?: number\n  staffNo: string\n  username: string\n',
    ),
    # 4. 后端行 -> 表单
    (
        "  userId: row?.userId,\n  username: row?.username ?? '',\n",
        "  userId: row?.userId,\n  staffNo: row?.staffNo ?? '',\n  username: row?.username ?? '',\n",
    ),
    # 5. 表单 -> 提交体
    (
        'const buildPayload = (): StaffForm => ({\n  username: form.model.username.trim(),\n',
        'const buildPayload = (): StaffForm => ({\n  staffNo: form.model.staffNo.trim(),\n  username: form.model.username.trim(),\n',
    ),
    # 6. 默认模型
    (
        '  defaultModel: () => ({\n    userId: undefined,\n    username: \'\',\n',
        '  defaultModel: () => ({\n    userId: undefined,\n    staffNo: \'\',\n    username: \'\',\n',
    ),
    # 7. 说明注释
    (
        ' * 账号与角色不可改：账号是登录凭据，改了会让该员工手上的 token 与历史\n'
        ' * 记录对不上；角色由后端固定为「站点员工」。\n',
        ' * 编号可改（编号即登录账号）：后端会同步 username 并校验唯一性，'
        '旧编号进台账\n'
        ' * 永久占用、不再发给别人。角色由后端固定为「站点员工」。\n',
    ),
    # 8. 样式
    (
        '/* 姓名未填写：留白会让人以为是渲染问题，用浅色破折号明确表示「没有」 */\n',
        '/* 新增员工时编号由后端分配，这里只做提示，不给输入框 */\n'
        '.staff-no-auto {\n'
        '  color: var(--el-text-color-placeholder);\n'
        '  line-height: 32px;\n'
        '}\n\n'
        '/* 姓名未填写：留白会让人以为是渲染问题，用浅色破折号明确表示「没有」 */\n',
    ),
], "staff page")

# ============ i18n ============
patch(BASE + "/lang/zh-CN/biz.ts", [
    ("    staffNoPlaceholder: '如 YG001',\n",
     "    staffNoPlaceholder: '如 YG001',\n"
     "    staffNoAuto: '保存后自动分配，编号即登录账号',\n"),
], "zh-CN")

patch(BASE + "/lang/en-US/biz.ts", [
    ("    staffNoPlaceholder: 'e.g. YG001',\n",
     "    staffNoPlaceholder: 'e.g. YG001',\n"
     "    staffNoAuto: 'Assigned on save; the number is the login account',\n"),
], "en-US")
