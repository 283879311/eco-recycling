#!/usr/bin/env python3
# 生成脱敏备份副本：文本文件 -> _sanitize/，二进制另计
import os, io, shutil, json, re, re

ROOT = "."
OUT = "_sanitize"
DIRS = ["_patch", "_probe", "_review", "staging", "stage2", "verify",
        "feature-setting", "feature-nearby", "feature-category", "_archive"]
FILES = ["P1-01-入口复核与修订-20261205.md", "P1-01-入口复核与修订-v3-20261205.md",
         "P1-01-入口复核与修订-v4-20261205.md", "eco-recycling-2f4efb0-src.zip",
         "变更说明-批次F-货物分类设置-简版.md"]
BIN = {".png", ".jpg", ".jpeg", ".gif", ".zip", ".gz", ".tar", ".ico", ".woff",
       ".woff2", ".ttf", ".pdf", ".db", ".xlsx", ".docx", ".mp4"}

REPL = [
    ("<DB_PASSWORD>", "<DB_PASSWORD>"),
    ("<JWT_SECRET>", "<JWT_SECRET>"),
    ("<ADMIN_JWT_SECRET>", "<ADMIN_JWT_SECRET>"),
    ("<WECHAT_SECRET>", "<WECHAT_SECRET>"),
    ("<TIANDITU_TK>", "<TIANDITU_TK>"),
    ("<TIANDITU_BROWSER_TK>", "<TIANDITU_BROWSER_TK>"),
    ("<SERVER_IP>", "<SERVER_IP>"),
    ("<TEST_PASSWORD>", "<TEST_PASSWORD>"),
    ("<DEV_FALLBACK_SECRET>", "<DEV_FALLBACK_SECRET>"),
    ("<DEV_FALLBACK_SECRET>", "<DEV_FALLBACK_SECRET>"),
]

# 需要按上下文替换的口令，避免误伤 "0123456789"、i18n 文案等
REGEX_REPL = [
    (re.compile(r"(?i)([\"']?(?:password|passwd|pwd)[\"']?\s*[:=]\s*)[\"']123456[\"']"),
     r"\1\"<PASSWORD>\""),
    (re.compile(r"(sys_user_initPassword',\s*)'123456'"), r"\1'<INIT_PASSWORD>'"),
    (re.compile(r"ADMIN_PWD\",\s*\"123456\""), "ADMIN_PWD\", \"<PASSWORD>\""),
]


if os.path.isdir(OUT):
    shutil.rmtree(OUT)
os.makedirs(OUT)

text_files, bin_files, redacted = [], [], []
for d in DIRS:
    for r, _, fs in os.walk(d):
        for f in fs:
            p = os.path.join(r, f)
            (bin_files if os.path.splitext(f)[1].lower() in BIN else text_files).append(p)
for f in FILES:
    if os.path.exists(f):
        (bin_files if os.path.splitext(f)[1].lower() in BIN else text_files).append(f)

for p in text_files:
    rel = os.path.relpath(p, ROOT).replace("\\", "/")
    dst = os.path.join(OUT, rel)
    os.makedirs(os.path.dirname(dst), exist_ok=True)
    raw = open(p, "rb").read()
    try:
        txt = raw.decode("utf-8")
        enc = "utf-8"
    except UnicodeDecodeError:
        txt = raw.decode("utf-8", "replace")
        enc = "utf-8-replace"
    n = 0
    for a, b in REPL:
        if a in txt:
            n += txt.count(a)
            txt = txt.replace(a, b)
    for rx, rep in REGEX_REPL:
        txt, k = rx.subn(rep, txt)
        n += k
    for rx, rep in REGEX_REPL:
        txt, k = rx.subn(rep, txt)
        n += k
    io.open(dst, "w", encoding="utf-8", newline="\n").write(txt)
    if n:
        redacted.append((rel, n))

io.open(os.path.join(OUT, "_binary_manifest.json"), "w", encoding="utf-8").write(
    json.dumps([(os.path.relpath(p, ROOT).replace("\\", "/"), os.path.getsize(p)) for p in bin_files],
               ensure_ascii=False, indent=1))
print("文本 %d 个 / 二进制 %d 个 / 脱敏命中 %d 个文件" % (len(text_files), len(bin_files), len(redacted)))
for rel, n in redacted:
    print("  %3d 处  %s" % (n, rel))
