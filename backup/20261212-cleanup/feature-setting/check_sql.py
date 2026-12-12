import re
import pathlib
from collections import Counter, defaultdict

s = pathlib.Path("config/db.sql").read_text(encoding="utf-8")

# 按 "INSERT INTO <table>" 收集每个 VALUES 元组的值个数（能处理引号内的逗号与括号）
stats = defaultdict(Counter)
examples = {}

current = None
i = 0
n = len(s)
while i < n:
    m = re.compile(r"INSERT (?:IGNORE )?INTO (\w+)").search(s, i)
    if not m:
        break
    table = m.group(1)
    j = s.find("VALUES", m.end())
    if j == -1:
        break
    k = j + len("VALUES")
    # 跳过空白
    while k < n and s[k] in " \t\r\n":
        k += 1
    if k >= n or s[k] != "(":
        i = k
        continue
    # 扫描到与之匹配的右括号，逐字符走引号状态；顶层每遇到一个 "(" 就深入一层
    depth = 0
    in_str = False
    vals = 1
    start = k
    while k < n:
        c = s[k]
        if in_str:
            if c == "\\":
                k += 2
                continue
            if c == "'":
                in_str = False
        else:
            if c == "'":
                in_str = True
            elif c == "(":
                depth += 1
            elif c == ")":
                depth -= 1
                if depth == 0:
                    break
            elif c == "," and depth == 1:
                vals += 1
        k += 1
    stats[table][vals] += 1
    if table not in examples:
        examples[table] = s[start:k + 1][:120]
    i = k + 1

print("表 -> 值个数分布（值个数: 出现次数）")
for table, c in sorted(stats.items(), key=lambda kv: -sum(kv[1].values())):
    print(f"  {table:24s} {dict(c)}")
