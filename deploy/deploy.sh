#!/usr/bin/env bash
# 大件垃圾清运系统 · 阶段 5 构建脚本（以 hp 身份执行，无需 root）
#   用法：bash deploy.sh
#   作用：编译后端 → 规范检查 → 构建前端 dist → 安装并重启两个用户级服务 → 冒烟
#   产物：后端 API http://<IP>:8000、后台页面 http://<IP>:18000（同域反代 /api /app /static）
#   仅当改用域名 + HTTPS 时，才需要 root（或宝塔面板）放 nginx 配置。
set -euo pipefail

ROOT=/home/hp/go-admin
GO_ENV=/home/hp/miniconda3/envs/goadmin
NODE_ENV_DIR=/home/hp/miniconda3/envs/goadminui
PNPM_BIN=/home/hp/.local/bin/pnpm

step() { printf '\n\033[1;36m== %s ==\033[0m\n' "$*"; }

step "1/4 后端编译（CGO_ENABLED=0，产物 backend/go-admin）"
cd "$ROOT/backend"
PATH="$GO_ENV/bin:$PATH" CGO_ENABLED=0 go build -o go-admin .
ls -lh go-admin

step "2/4 后端规范检查（AGENTS.md 契约）"
PATH="$GO_ENV/bin:$PATH" make checksilent UI_DIR=../web/src

step "3/4 前端构建（rolldown 必须 NAPI_RS_FORCE_WASI=1）"
cd "$ROOT/web"
export PATH="$NODE_ENV_DIR/bin:$HOME/.local/bin:$PATH"
NAPI_RS_FORCE_WASI=1 "$PNPM_BIN" build:prod
ls -lh dist/index.html
echo "dist 模块 chunk（产物在 dist/js/）："
ls dist/js 2>/dev/null | grep -E 'order|supply|trace|stat|bizOrder' || true

step "4/5 安装/重启用户级服务（api:8000 + web:18000，无需 root）"
mkdir -p "$HOME/.config/systemd/user"
cp "$ROOT/deploy/gaclean-api.user.service" "$HOME/.config/systemd/user/gaclean-api.service"
cp "$ROOT/deploy/gaclean-web.user.service" "$HOME/.config/systemd/user/gaclean-web.service"
systemctl --user daemon-reload
systemctl --user enable --now gaclean-api gaclean-web
systemctl --user restart gaclean-api gaclean-web
loginctl enable-linger "$(id -un)" >/dev/null 2>&1 || true
sleep 3
systemctl --user is-active gaclean-api gaclean-web

step "5/5 冒烟（页面 + 接口，均经由 18000 同域）"
curl -s -o /dev/null -w "GET /            = %{http_code}\n" http://127.0.0.1:18000/
curl -s -o /dev/null -w "GET /biz/order   = %{http_code}\n" http://127.0.0.1:18000/biz/order
curl -s -o /dev/null -w "GET /api/v1/health = %{http_code}\n" http://127.0.0.1:18000/api/v1/health
curl -s -o /dev/null -w "GET /api/v1/captcha = %{http_code}\n" http://127.0.0.1:18000/api/v1/captcha
# 冒烟只验路由在不在：空 body 必然鉴权失败，返回 200+body code 即说明接口已注册。
curl -s -o /dev/null -w "POST /app/staff/login = %{http_code}\n" -X POST \
  http://127.0.0.1:18000/app/staff/login -H 'Content-Type: application/json' -d '{}'

cat <<'EOF'

已完成：后端 http://<IP>:8000（API/图片）、前端 http://<IP>:18000（页面 + 同域反代）。
以下两条仅在改用域名 + HTTPS 时才需要 root（或宝塔面板）：

# ① 放 nginx 配置（__DOMAIN__ 换成实际域名；upstream 指向 18000 而不是 8000）
sudo cp /home/hp/go-admin/deploy/nginx-gaclean.conf /www/server/panel/vhost/nginx/gaclean.conf
sudo sed -i 's/__DOMAIN__/你的域名/g' /www/server/panel/vhost/nginx/gaclean.conf
sudo /www/server/nginx/sbin/nginx -t && sudo /www/server/nginx/sbin/nginx -s reload

# ② 证书（宝塔面板申请 Let's Encrypt，或 certbot）
EOF
