import io

VUE = "/home/hp/go-admin/web/src/views/biz/staff/index.vue"
ZH = "/home/hp/go-admin/web/src/lang/zh-CN/biz.ts"
EN = "/home/hp/go-admin/web/src/lang/en-US/biz.ts"

def patch(path, pairs, tag):
    with io.open(path, "r", encoding="utf-8") as f:
        src = f.read()
    for old, new in pairs:
        n = src.count(old)
        if n != 1:
            print("ABORT %s [%s]: %d matches" % (path, tag, n))
            raise SystemExit(1)
        src = src.replace(old, new)
    with io.open(path, "w", encoding="utf-8", newline="\n") as f:
        f.write(src)
    print("patched %s (%s)" % (path.split("/src/")[-1], tag))

# 1. 搜索区：删掉「登录账号」框（编号即账号，编号框已经能搜到）
patch(VUE, [
    (
        "      <el-form-item :label=\"$t('biz.staff.username')\">\n"
        "        <el-input\n"
        "          v-model=\"table.query.username\"\n"
        "          :placeholder=\"$t('biz.staff.usernamePlaceholder')\"\n"
        "          clearable\n"
        "        />\n"
        "      </el-form-item>\n",
        "",
    ),
], "search")

# 2. 提示文案缩短，避免两行换行
patch(ZH, [
    ("    staffNoAuto: '保存后自动分配，编号即登录账号',\n",
     "    staffNoAuto: '保存后自动分配，即登录账号',\n"),
], "zh-CN")

patch(EN, [
    ("    staffNoAuto: 'Assigned on save; the number is the login account',\n",
     "    staffNoAuto: 'Auto-assigned; also the login account',\n"),
], "en-US")
