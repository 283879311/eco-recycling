import io

def patch(p, pairs):
    t = io.open(p, encoding='utf-8').read()
    for old, new in pairs:
        assert t.count(old) == 1, (p, old[:40], t.count(old))
        t = t.replace(old, new)
    io.open(p, 'w', encoding='utf-8').write(t)
    print('patched', p)

patch('/home/hp/go-admin/backend/app/staff/router/staff_bind_router.go', [
("""// 与 /app/staff/* 平级而不是并入：新接口按要求统一用 staff 命名，
// 旧路由的整批重命名单独进行，避免一次改动影响线上旧版小程序。""",
"""// 单独一个文件注册、与 /app/staff/* 的业务路由拆开维护：这组接口免 JWT，
// 鉴权口径和业务接口完全不同，混在一起容易误加中间件。"""),
])

patch('/home/hp/go-admin/deploy/deploy.sh', [
("""curl -s -o /dev/null -w "POST /app/driver/login = %{http_code}\\n" -X POST \\
  http://127.0.0.1:18000/app/driver/login -H 'Content-Type: application/json' \\
  -d '{"username":"driver01","password":"Driver@2026"}'""",
"""# 冒烟只验路由在不在：空 body 必然鉴权失败，返回 200+body code 即说明接口已注册。
curl -s -o /dev/null -w "POST /app/staff/login = %{http_code}\\n" -X POST \\
  http://127.0.0.1:18000/app/staff/login -H 'Content-Type: application/json' -d '{}'"""),
])
