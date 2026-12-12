import yaml, io, sys

p = "/home/hp/go-admin/backend/config/settings.yml"
d = yaml.safe_load(io.open(p, encoding="utf-8"))
print("top keys:", list(d.keys()))
for k in d:
    if isinstance(d[k], dict):
        print("  " + k + " -> " + ", ".join(list(d[k].keys())[:14]))

def find(node, path=""):
    if isinstance(node, dict):
        for k, v in node.items():
            np = path + "/" + k
            if k == "wechat" and isinstance(v, dict):
                print("FOUND wechat at", np, "appid=", v.get("appid"), "secret_len=", len(str(v.get("secret") or "")))
            find(v, np)

find(d)
