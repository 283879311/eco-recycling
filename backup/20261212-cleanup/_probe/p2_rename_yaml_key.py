#!/usr/bin/env python3
# P2 部署：把 settings.yml 的 extend.driver 改名为 extend.staff（只动扩展块里那个键）
import io, sys

PATH = "/home/hp/go-admin/backend/config/settings.yml"
lines = io.open(PATH, encoding="utf-8").read().split("\n")

hits = [i for i, l in enumerate(lines)
        if l == "    driver:" and i + 1 < len(lines) and lines[i + 1] == "      jwt:"]
if len(hits) != 1:
    sys.exit("FAIL 期望 1 处 extend.driver，实际 %d 处" % len(hits))

i = hits[0]
lines[i] = "    staff:"
io.open(PATH, "w", encoding="utf-8", newline="\n").write("\n".join(lines))
print("OK settings.yml 第 %d 行：driver: -> staff:" % (i + 1))
