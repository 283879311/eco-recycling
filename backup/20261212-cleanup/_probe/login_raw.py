import sys, urllib.request, urllib.error

code = sys.argv[1]
uuid = open("/tmp/cap.id").read().strip()
body = ('{"username":"admin","password":\"<PASSWORD>\","code":"%s","uuid":"%s"}' % (code, uuid)).encode()
req = urllib.request.Request(
    "http://127.0.0.1:8000/api/v1/login",
    data=body, headers={"Content-Type": "application/json"}, method="POST")
try:
    with urllib.request.urlopen(req, timeout=10) as r:
        status, hdrs, raw = r.status, r.headers, r.read().decode()
except urllib.error.HTTPError as e:
    status, hdrs, raw = e.code, e.headers, e.read().decode()

print("HTTP", status)
for k, v in hdrs.items():
    print("H:", k, "=", v[:60])
print("BODY:", raw[:500])
