#!/bin/sh
# 验证慢接口不再被 WriteTimeout 掐断。只读，不写库。

python3 - > /tmp/dtk.txt <<'PY'
import hmac, hashlib, base64, json, time

def b64(b):
    return base64.urlsafe_b64encode(b).rstrip(b"=")

secret = b"<JWT_SECRET>"
hdr = b64(json.dumps({"alg": "HS256", "typ": "JWT"}, separators=(",", ":")).encode())
now = int(time.time())
pl = b64(json.dumps({
    "identity": 2, "nice": "YG001", "driverId": 2, "rolekey": "recycler",
    "exp": now + 3600, "orig_iat": now,
}, separators=(",", ":")).encode())
msg = hdr + b"." + pl
print((msg + b"." + b64(hmac.new(secret, msg, hashlib.sha256).digest())).decode())
PY

TK=$(cat /tmp/dtk.txt)

echo "=== location/reverse x6 直连 8000（调天地图，历史 2.1s 量级）==="
i=1
while [ $i -le 6 ]; do
  R=$(curl -s -o /dev/null -m 60 -w "http=%{http_code} time=%{time_total}s" \
      -H "Authorization: Bearer $TK" \
      "http://127.0.0.1:8000/app/driver/location/reverse?lng=121.4741&lat=30.91803" 2>&1)
  echo "  第 $i 次: $R"
  i=$((i+1))
done

echo "=== 经代理 18000 x3（验证不再 502）==="
i=1
while [ $i -le 3 ]; do
  R=$(curl -s -o /dev/null -m 60 -w "http=%{http_code} time=%{time_total}s" \
      -H "Authorization: Bearer $TK" \
      "http://127.0.0.1:18000/app/driver/location/reverse?lng=116.397452&lat=39.908747" 2>&1)
  echo "  第 $i 次: $R"
  i=$((i+1))
done

echo "=== 代理日志：近 5 分钟有无 proxy 错误 / 502 ==="
journalctl --user -u gaclean-web --since "5 min ago" --no-pager 2>/dev/null | grep -E "\[proxy\]| 502 " | tail -8
echo "  （上面为空即无错误）"

rm -f /tmp/dtk.txt
