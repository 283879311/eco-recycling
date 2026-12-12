#!/bin/sh
# C 组：姓名锁定、同值重复、正常写入链路
TK=$(cat /tmp/tk.txt)
BASE=http://127.0.0.1:8000/app/driver/profile
NAME31=$(python3 -c 'print("测"*31)')

probe() {
  desc="$1"; body="$2"
  printf '%s' "$body" > /tmp/body.json
  out=$(curl -s -m 10 -X POST "$BASE" \
    -H "Authorization: Bearer $TK" -H "Content-Type: application/json" \
    --data-binary @/tmp/body.json)
  code=$(printf '%s' "$out" | python3 -c 'import sys,json;print(json.load(sys.stdin).get("code"))' 2>/dev/null)
  msg=$(printf '%s' "$out" | python3 -c 'import sys,json;print(json.load(sys.stdin).get("msg"))' 2>/dev/null)
  printf '%-38s -> code=%s  msg=%s\n' "$desc" "$code" "$msg"
}

echo "--- C1 姓名已登记后改名（应拒绝）---"
probe "realName 改成 张三" '{"realName":"张三"}'

echo "--- C2 同值重复提交（RowsAffected=0 回归点）---"
probe "realName 原值重发（31 个测）" "{\"realName\":\"$NAME31\"}"

echo "--- C3 正常写入手机号 ---"
probe "phone 13900000777" '{"phone":"13900000777"}'
echo "   库内核对："
mysql -h127.0.0.1 -P33068 -ugoadmin -p<DB_PASSWORD> goadmin --default-character-set=utf8mb4 \
  -N -e "SELECT CONCAT('   nick=',IFNULL(nick_name,'NULL'),' | phone=',IFNULL(phone,'NULL'),' | wxnick=',IFNULL(wx_nick_name,'NULL')) FROM sys_user WHERE user_id=116;" 2>/dev/null

echo "--- C4 同手机号再发一次（应 200，不该报账号不存在）---"
probe "phone 同值重发" '{"phone":"13900000777"}'

echo "--- C5 昵称写入 / 兼容字段 / 清空 ---"
probe "wxNickName 写入 张三的微信" '{"wxNickName":"张三的微信"}'
probe "仅 nickName 兼容字段 老客户端" '{"nickName":"老客户端昵称"}'
probe "wxNickName 显式清空" '{"wxNickName":""}'
probe "空对象（不发任何字段）" '{}'

echo "   库内最终核对："
mysql -h127.0.0.1 -P33068 -ugoadmin -p<DB_PASSWORD> goadmin --default-character-set=utf8mb4 \
  -N -e "SELECT CONCAT('   nick=',IFNULL(nick_name,'NULL'),' | phone=',IFNULL(phone,'NULL'),' | wxnick=',IFNULL(wx_nick_name,'NULL')) FROM sys_user WHERE user_id=116;" 2>/dev/null

echo "--- C6 GET /me 与库一致性 ---"
curl -s -m 8 -H "Authorization: Bearer $TK" http://127.0.0.1:8000/app/driver/me \
  | python3 -c 'import sys,json;d=json.load(sys.stdin)["data"];print("   me -> nick=%r phone=%r wxNick=%r"%(d["nickName"],d["phone"],d["wxNickName"]))'
