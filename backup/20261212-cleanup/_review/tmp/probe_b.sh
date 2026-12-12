#!/bin/sh
# 司机端资料接口自测探针（只读 + 校验类，不写库）
TK=$(cat /tmp/tk.txt)
BASE=http://127.0.0.1:8000/app/driver/profile

# usage: probe <desc> <json-body>
probe() {
  desc="$1"; body="$2"
  printf '%s' "$body" > /tmp/body.json
  out=$(curl -s -m 10 -X POST "$BASE" \
    -H "Authorization: Bearer $TK" \
    -H "Content-Type: application/json" \
    --data-binary @/tmp/body.json)
  code=$(printf '%s' "$out" | python3 -c 'import sys,json;print(json.load(sys.stdin).get("code"))' 2>/dev/null)
  msg=$(printf '%s' "$out" | python3 -c 'import sys,json;print(json.load(sys.stdin).get("msg"))' 2>/dev/null)
  printf '%-46s -> code=%s  msg=%s\n' "$desc" "$code" "$msg"
}

echo "--- B1 姓名空串 ---"
probe "realName 空串" '{"realName":""}'
probe "realName 仅空格" '{"realName":"   "}'
probe "realName 33 个汉字" "{\"realName\":\"$(python3 -c 'print("测"*33)')\"}"
probe "realName 含换行" '{"realName":"张\n三"}'
probe "realName 32 个汉字（应通过校验）" "{\"realName\":\"$(python3 -c 'print("测"*31)')\"}"

echo "--- B2 手机号 ---"
probe "phone 10 位" '{"phone":"1390000000"}'
probe "phone 12 位" '{"phone":"139000000012"}'
probe "phone 2 开头" '{"phone":"23900000001"}'
probe "phone 11 位含字母" '{"phone":"1390000000a"}'
probe "phone 被 admin 占用 13818888888" '{"phone":"13818888888"}'

echo "--- B3 昵称协议 ---"
probe "wxNickName 与 nickName 不一致" '{"wxNickName":"甲","nickName":"乙"}'
probe "wxNickName 33 个字" "{\"wxNickName\":\"$(python3 -c 'print("昵"*33)')\"}"
