import io

PATH = "/home/hp/go-admin/web/src/views/biz/staff/index.vue"

OLD = (
    "/** 微信注册账号（wx_ + 完整 openid）在列表里截断显示，完整值走 tooltip。 */\n"
    "const ACCOUNT_DISPLAY_MAX = 14\n"
    "\n"
    "const isLongAccount = (account?: string) => (account ?? '').length > ACCOUNT_DISPLAY_MAX\n"
    "\n"
    "const shortAccount = (account?: string) => {\n"
    "  const value = account ?? ''\n"
    "  if (!value) return '-'\n"
    "  return isLongAccount(value) ? value.slice(0, ACCOUNT_DISPLAY_MAX) + '…' : value\n"
    "}\n"
    "\n"
)

with io.open(PATH, "r", encoding="utf-8") as f:
    src = f.read()

if src.count(OLD) != 1:
    print("ABORT: anchor matched %d" % src.count(OLD))
    raise SystemExit(1)

with io.open(PATH, "w", encoding="utf-8", newline="\n") as f:
    f.write(src.replace(OLD, ""))
print("removed dead account-truncation helpers")
