#!/usr/bin/env python3
# 生成「待删文件确认清单」md：逐文件路径 + 字节数 + 分组小计
import os, io

ROOT = r"C:/Users/tcmag/WorkBuddy/2026-11-27-13-53-29"
OUT = os.path.join(ROOT, "确认清单-待删文件-20261212.md")

LOCAL_DIRS = ["_patch", "_probe", "_review", "staging", "stage2", "verify",
              "feature-setting", "feature-nearby", "feature-category", "_archive"]
LOCAL_FILES = [
    "P1-01-入口复核与修订-20261205.md",
    "P1-01-入口复核与修订-v3-20261205.md",
    "P1-01-入口复核与修订-v4-20261205.md",
    "eco-recycling-2f4efb0-src.zip",
    "变更说明-批次F-货物分类设置-简版.md",
]
SRV_DIRS = ["/home/hp/_backup_appdriver_a_20261210",
            "/home/hp/_backup_community_points_20261210", "/tmp/p3a-bak"]
KEEP_DIRS = ["/home/hp/backup"]

def walk(base):
    rows = []
    for r, d, fs in os.walk(base):
        for f in fs:
            if f in ("_srv_list.txt",):
                continue
            p = os.path.join(r, f)
            rel = os.path.relpath(p, ROOT).replace("\\", "/")
            rows.append((rel, os.path.getsize(p)))
    return sorted(rows)

def human(n):
    for u in ("B", "K", "M", "G"):
        if n < 1024 or u == "G":
            return ("%d%s" % (n, u)) if u == "B" else ("%.1f%s" % (n, u))
        n /= 1024.0

srv = []
for ln in io.open(os.path.join(ROOT, "_probe", "_srv_list.txt"), encoding="utf-8"):
    ln = ln.strip()
    if "|" not in ln:
        continue
    sz, p = ln.split("|", 1)
    srv.append((p, int(sz)))

out = []
out.append("# 待删文件确认清单（2026-12-12 23:40）\n")
out.append("生成后**尚未删除任何文件**。确认后在对应分组上打勾即可执行。\n")
out.append("总计：本地 %d 文件、服务器 %d 文件。\n" % (0, len(srv)))

grand = 0
# A 本地目录
out.append("\n## A. 本地工作区整目录删除（历史批次产物）\n")
for d in LOCAL_DIRS:
    base = os.path.join(ROOT, d)
    rows = walk(base)
    tot = sum(s for _, s in rows)
    grand += tot
    out.append("\n### A. `%s/` — %d 个文件，合计 %s\n" % (d, len(rows), human(tot)))
    out.append("| 文件 | 大小 |\n|---|---|\n")
    for rel, s in rows:
        out.append("| `%s` | %s |\n" % (rel, human(s)))

# B 本地根文件
out.append("\n## B. 本地根目录单文件删除（重复版本/已被 git 取代）\n")
out.append("\n| 文件 | 大小 | 理由 |\n|---|---|---|\n")
reasons = {
    "P1-01-入口复核与修订-20261205.md": "同文档 4 个迭代中最旧版，v5 为终版",
    "P1-01-入口复核与修订-v3-20261205.md": "被 v4/v5 取代",
    "P1-01-入口复核与修订-v4-20261205.md": "被 v5 取代",
    "eco-recycling-2f4efb0-src.zip": "12-06 源码快照，已被 git 仓库取代",
    "变更说明-批次F-货物分类设置-简版.md": "与完整版重复",
}
for f in LOCAL_FILES:
    p = os.path.join(ROOT, f)
    s = os.path.getsize(p) if os.path.exists(p) else 0
    grand += s
    out.append("| `%s` | %s | %s |\n" % (f, human(s), reasons.get(f, "")))

out.append("\n本地合计：**%s**（A + B）\n" % human(grand))

# C 服务器单文件
out.append("\n## C. 服务器单文件删除（真残留）\n")
out.append("\n| 路径 | 大小 | 说明 |\n|---|---|---|\n")
single = [(p, s) for p, s in srv if not any(p.startswith(d + "/") for d in SRV_DIRS + KEEP_DIRS)]
sg = 0
for p, s in single:
    sg += s
    note = ""
    if p.endswith(".bak-a8-20261210214648") or "bak-a8b" in p or "bak-a8-20261210215131" in p:
        note = "12-10 A8 批次源码备份"
    elif p.endswith(".png"):
        note = "12-04 调 UI 截图"
    elif p.endswith("package-clean.json"):
        note = "0 字节空文件"
    elif p.startswith("/tmp/"):
        note = "诊断输出/日志残留"
    out.append("| `%s` | %s | %s |\n" % (p, human(s), note))
out.append("\n小计：**%s**\n" % human(sg))

# D 服务器目录
out.append("\n## D. 服务器目录（需你重点确认）\n")
dg = 0
for d in SRV_DIRS:
    rows = [(p, s) for p, s in srv if p.startswith(d + "/")]
    tot = sum(s for _, s in rows)
    dg += tot
    out.append("\n### D. `%s/` — %d 个文件，%s\n" % (d, len(rows), human(tot)))
    if d == "/home/hp/backup":
        out.append("\n> ⚠️ 这是**数据库快照**（mysqldump / sqlite 文件），不是代码备份。删了就没有该时点的库快照。建议保留。\n\n")
    elif d == "/home/hp/_backup_community_points_20261210":
        out.append("\n> ⚠️ 内含 `biz_community_data.sql`（站点数据快照）与 `rollback_sql_20261203.tar.gz`；代码部分 git 已覆盖。\n\n")
    elif d == "/home/hp/_backup_appdriver_a_20261210":
        out.append("\n> 全部为代码副本（12-10 批次前），git 已覆盖，可删。\n\n")
    else:
        out.append("\n> P3A 批次前的 backend 源码镜像（我留的临时快照），可删。\n\n")
    out.append("| 文件 | 大小 |\n|---|---|\n")
    for p, s in rows:
        out.append("| `%s` | %s |\n" % (p, human(s)))
out.append("\n服务器合计：**%s**（C + D）\n" % human(sg + dg))
out.append("\n---\n\n## E. 建议保留：数据库快照（未列入删除）\n")
out.append("\n这 4 个是**库快照**（12-01 站点改造前 / 12-10 迁移前 / 被淘汰的 sqlite 库 / 测试单）。删了该时点无法回溯，故排除在删除范围外。\n")
out.append("\n| 路径 | 大小 |\n|---|---|\n")
for p, s in [(p, s) for p, s in srv if p.startswith("/home/hp/backup/")]:
    out.append("| `%s` | %s |\n" % (p, human(s)))
out.append("\n## F. 待你定（本清单未列入删除）\n")
out.append("| 项 | 大小 | 为什么没列入 |\n|---|---|---|\n")
out.append("| `P1-修复前基线-20261205.md`、`P1-01-红轮证据-20261206.md`、`P1-01-首版补丁-主机核验-20261206.md` | 35.1K | P1-01 过程证据，删了以后复盘无据；建议移入 `_archive/` 而非删除 |\n")
out.append("| `/home/hp/_backup_community_points_20261210/biz_community_data.sql` | 9.5K | 站点数据快照（同目录其余为代码副本） |\n")
out.append("| 服务器 `web/node_modules` | 476M | 构建必需 |\n")
out.append("| 服务器 `web/dist` | 8.7M | 现网正在运行的产物 |\n")
out.append("| `miniprogram/` 6 个漂移文件 | — | 本地领先，属「同步」任务，不是清理 |\n")

io.open(OUT, "w", encoding="utf-8", newline="\n").write("".join(out))
print("written:", OUT)
print("local files:", sum(len(walk(os.path.join(ROOT, d))) for d in LOCAL_DIRS) + len(LOCAL_FILES))
print("srv files:", len(srv))
print("local total:", human(grand), " srv total:", human(sg + dg))
