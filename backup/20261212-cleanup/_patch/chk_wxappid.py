import json, urllib.request, urllib.parse, sys

APPID = "wxfe0c85740e8dbf4b"
SECRET = "<WECHAT_SECRET>"

q = urllib.parse.urlencode({
    "grant_type": "client_credential",
    "appid": APPID,
    "secret": SECRET,
})
try:
    with urllib.request.urlopen("https://api.weixin.qq.com/cgi-bin/token?" + q, timeout=15) as r:
        d = json.loads(r.read().decode("utf-8"))
except Exception as e:
    print("REQUEST_FAILED:", type(e).__name__, e)
    sys.exit(2)

print("errcode =", d.get("errcode"))
print("errmsg  =", d.get("errmsg"))
print("token_ok=", bool(d.get("access_token")))
print("expires =", d.get("expires_in"))
