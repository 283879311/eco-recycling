# -*- coding: utf-8 -*-
"""订单 -> 回收单（后台 web/src + backend）。只改展示文案/注释，不动标识符。"""
import io
import os
import sys

ROOT = "/home/hp/go-admin"

CN_RULES = [
    ("订单状态无效", "回收单状态无效"),
    ("已取消的订单不能做回场结算", "已取消的回收单不能做回场结算"),
    ("该订单还没有收运现场", "该回收单还没有收运现场"),
    ("单个订单最多 20 个", "单个回收单最多 20 个"),
    ("订单不存在", "回收单不存在"),
    ("逗号分隔的订单ID", "逗号分隔的回收单ID"),
    ("订单状态", "回收单状态"),
    ("订单号", "回收单号"),
    ("订单", "回收单"),
]

# 英文按整串替换，避免碰到 "point order"（点位顺序）
EN_RULES = [
    ("title: 'Recycle Orders'", "title: 'Recycling Orders'"),
    ("orderNo: 'Order No.'", "orderNo: 'Recycling No.'"),
    ("orderNoPlaceholder: 'Enter order number'", "orderNoPlaceholder: 'Enter recycling number'"),
    ("orderStatus: 'Order status'", "orderStatus: 'Recycling status'"),
    ("statusPlaceholder: 'Order status'", "statusPlaceholder: 'Recycling status'"),
    ("'Pickup orders are limited to your own stations", "'Recycling orders are limited to your own stations"),
    ("sourcePlaceholder: 'Order source'", "sourcePlaceholder: 'Document source'"),
    ("to mark this order completed", "to mark this recycling order completed"),
    ("Settlement saved, the order is completed", "Settlement saved, the recycling order is completed"),
    ("This order already has a settlement record; saving will overwrite it",
     "This recycling order already has a settlement record; saving will overwrite it"),
    ("createTitle: 'Create order'", "createTitle: 'Create recycling order'"),
    ("ruleSource: 'Select an order source'", "ruleSource: 'Select a document source'"),
    ("hasUpdateTip: 'This order is settled", "hasUpdateTip: 'This recycling order is settled"),
    ("silentProbingTip: 'Settled orders no longer refresh", "silentProbingTip: 'Settled recycling orders no longer refresh"),
    ("trackEmpty: 'No location recorded for this order", "trackEmpty: 'No location recorded for this recycling order"),
]

targets = []
for base, exts in (
    (os.path.join(ROOT, "web/src"), (".ts", ".vue")),
    (os.path.join(ROOT, "backend"), (".go", ".sql")),
):
    for dirpath, dirnames, filenames in os.walk(base):
        if "node_modules" in dirpath or "/dist" in dirpath:
            continue
        for fn in filenames:
            if fn.endswith(exts) and not fn.endswith(".bak"):
                targets.append(os.path.join(dirpath, fn))

changed = []
for path in sorted(set(targets)):
    src = io.open(path, encoding="utf-8", newline="").read()
    out = src
    hits = 0
    if path.startswith(os.path.join(ROOT, "web/src/lang/en-US")):
        for old, new in EN_RULES:
            n = out.count(old)
            if n:
                hits += n
                out = out.replace(old, new)
    for old, new in CN_RULES:
        n = out.count(old)
        if n:
            hits += n
            out = out.replace(old, new)
    if out != src:
        io.open(path, "w", encoding="utf-8", newline="").write(out)
        changed.append((path.replace(ROOT + "/", ""), hits))

total = sum(h for _, h in changed)
for p, h in changed:
    print("%-56s %d" % (p, h))
print("files=%d hits=%d" % (len(changed), total))

left = 0
for path in sorted(set(targets)):
    s = io.open(path, encoding="utf-8", newline="").read()
    c = s.count("订单")
    if c:
        print("LEFT %s  %d" % (path.replace(ROOT + "/", ""), c))
        left += c
print("remaining_cn_order=%d" % left)
sys.exit(0)
