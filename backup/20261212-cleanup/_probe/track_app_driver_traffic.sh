#!/usr/bin/env bash
# 每日统计旧版小程序前缀 /app/driver 的请求量。
# 用途：判断「旧路由是否已真正无人使用」，连续 7 天为 0 才可安全删除
#       /app/driver 路由与 driver_id 列/JWT 旧 claim 等兼容层。
#
# 注意：journald 只保留有限的日志窗口，统计口径依赖 journalctl --user。
# 账号 hp 已开 linger，用户级 systemd timer 在无人登录时也会跑。
set -u

LOG=/home/hp/_ops/app_driver_traffic.log
FLAG=/home/hp/_ops/app_driver_ready_to_delete.flag
UNIT=gaclean-api
D=$(date -d "yesterday" +%F)

count_uri() {
    journalctl --user -u "$UNIT" --since "$1 00:00:00" --until "$1 23:59:59" \
        --no-pager 2>/dev/null | grep -c "\"uri\":\"$2"
}

DRIVER=$(count_uri "$D" "/app/driver")
STAFF=$(count_uri "$D" "/app/staff")

if [ ! -f "$LOG" ]; then
    printf 'date,count_driver,count_staff\n' > "$LOG"
fi

# 同一天重复执行时覆盖，避免多次运行把同一天写成多行
if grep -q "^$D," "$LOG"; then
    sed -i "/^$D,/d" "$LOG"
fi
echo "$D,$DRIVER,$STAFF" >> "$LOG"

# 连续 7 天为 0 判定（取最后 7 个数据行，跳过表头）
LAST7=$(tail -n 7 "$LOG")
ZERO_CNT=$(printf '%s\n' "$LAST7" | awk -F, 'NF==3 && $2==0 {c++} END{print c+0}')
ROWS=$(printf '%s\n' "$LAST7" | awk -F, 'NF==3 && $1 ~ /^[0-9]/{c++} END{print c+0}')

echo "$D driver=$DRIVER staff=$STAFF rows=$ROWS zero_days_in_last7=$ZERO_CNT"

if [ "$ROWS" -eq 7 ] && [ "$ZERO_CNT" -eq 7 ]; then
    {
        echo "READY $(date '+%F %T') 连续 7 天 /app/driver 零请求，可以评估删除旧路由。"
    } > "$FLAG"
else
    rm -f "$FLAG" 2>/dev/null
fi
