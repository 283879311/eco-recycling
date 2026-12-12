import io, os, re, shutil

PATH = "/home/hp/go-admin/backend/config/settings.yml"
BAK = PATH + ".bak-20261202-2238"
NEW_APPID = "wxfe0c85740e8dbf4b"
NEW_SECRET = "<WECHAT_SECRET>"

if not os.path.exists(BAK):
    shutil.copy2(PATH, BAK)
    print("backup -> " + BAK)
else:
    print("backup exists -> " + BAK)

with io.open(PATH, "r", encoding="utf-8") as f:
    lines = f.read().split("\n")

out = []
in_wechat = False
wechat_indent = 0
n_appid = 0
n_secret = 0

for line in lines:
    stripped = line.strip()
    indent = len(line) - len(line.lstrip(" "))

    if re.match(r"^\s*wechat:\s*$", line):
        in_wechat = True
        wechat_indent = indent
        out.append(line)
        continue

    if in_wechat and stripped and indent <= wechat_indent:
        in_wechat = False

    if in_wechat and re.match(r"^\s*appid:\s*\S+", line):
        out.append(" " * indent + "appid: " + NEW_APPID)
        n_appid += 1
        continue

    if in_wechat and re.match(r"^\s*secret:\s*\S+", line):
        out.append(" " * indent + "secret: " + NEW_SECRET)
        n_secret += 1
        continue

    out.append(line)

if n_appid != 1 or n_secret != 1:
    print("ABORT: matched appid=%d secret=%d (expect 1/1), file untouched" % (n_appid, n_secret))
    raise SystemExit(1)

with io.open(PATH, "w", encoding="utf-8", newline="\n") as f:
    f.write("\n".join(out))

print("updated appid=%d secret=%d" % (n_appid, n_secret))

# 回读确认（secret 打码）
with io.open(PATH, "r", encoding="utf-8") as f:
    for i, line in enumerate(f, 1):
        if "wechat:" in line:
            start = i
        if re.match(r"^\s*appid:", line) or re.match(r"^\s*secret:", line):
            k, _, v = line.strip().partition(": ")
            if k == "secret":
                v = v[:6] + "..." + v[-4:] + "  (len=%d)" % len(v)
            print("%4d  %s: %s" % (i, k, v))
