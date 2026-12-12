P1-01 v2 编译依赖：backend/config/db.sql

用途：go:embed 依赖，缺失会导致 go build 失败（bindata/embed 报错）。
位置：解压后放到工作副本的 backend/config/db.sql
来源：主机 /home/hp/go-admin/backend/config/db.sql（2026-11-30 20:10 版本）
大小：81737 B
SHA-256：22e274a0caa7f7dab1b289eaf6cfcc7245d2b1e33dd5a902ed40bef83498a783

注意：该文件被 .gitignore:32 排除，不属于基线提交内容，不要 commit。
settings.yml 同样被 .gitignore:26 排除；构建不需要它，跑集成测试请用 GO_ADMIN_TEST_MYSQL_DSN。
