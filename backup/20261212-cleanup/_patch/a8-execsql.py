#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""1：修 ExecSql 的「片段含 -- 就整段跳过」。

两个 initdb.go 实现逐字相同，一起改：
  backend/cmd/migrate/migration/models/initdb.go
  backend/app/admin/models/initdb.go
只替换「从 func ExecSql 到文件结尾」，前面内容不动。
"""
import io
import sys
import time
import shutil

BASE = "/home/hp/go-admin/backend/"
FILES = [
    BASE + "cmd/migrate/migration/models/initdb.go",
    BASE + "app/admin/models/initdb.go",
]
MARK = "func ExecSql(db *gorm.DB, filePath string) error {"

NEW = '''func ExecSql(db *gorm.DB, filePath string) error {
	raw, err := Ioutil(filePath)
	if err != nil {
		fmt.Println("数据库基础数据初始化脚本读取失败！原因:", err.Error())
		return err
	}

	// 种子文件习惯在建表语句前写 -- 说明。早先的实现只要片段里出现 "--" 就
	// 整段跳过，于是 biz_order 等 8 张业务表，连同 9029 菜单、字典类型和几条
	// sys_api 种子永远不会被创建——新环境 migrate 之后业务表全缺。这里改成
	// 先按行剔除纯注释行，再按 ";" 切分。
	//
	// 只处理整行注释：种子文件里没有行尾注释（"xxx; -- 说明"），而按字符找
	// "--" 会误伤字符串常量里的值。
	var b strings.Builder
	for _, line := range strings.Split(raw, "\\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "--") {
			continue
		}
		b.WriteString(line)
		b.WriteString("\\n")
	}

	for _, stmt := range strings.Split(b.String(), ";") {
		stmt = strings.TrimSpace(strings.ReplaceAll(stmt, "\\n", " "))
		if stmt == "" {
			continue
		}
		if err = db.Exec(stmt).Error; err != nil {
			log.Printf("error sql: %s", stmt)
			if !strings.Contains(err.Error(), "Query was empty") {
				return err
			}
		}
	}
	return nil
}

// Ioutil 读种子脚本。早先这里会把第一个换行删掉（注释称"多一行空格"），
// 实际效果是首行注释与第一条 INSERT 粘连成一行；改成按行过滤注释后，粘连
// 会让那条 INSERT 一起被当成注释丢掉，所以去掉这个替换，顺带统一换行符。
func Ioutil(filePath string) (string, error) {
	contents, err := config.ReadSeed(filePath)
	if err != nil {
		return "", err
	}
	s := strings.ReplaceAll(string(contents), "\\r\\n", "\\n")
	fmt.Printf("seed script %s: %d bytes\\n", filePath, len(s))
	return s, nil
}
'''


def main():
    for p in FILES:
        s = io.open(p, encoding="utf-8", newline="").read()
        if s.count(MARK) != 1:
            print("ABORT —— %s 里 ExecSql 出现 %d 次" % (p, s.count(MARK)))
            return 1
        if "HasPrefix(strings.TrimSpace(line), \"--\")" in s:
            print("ABORT —— %s 似乎已改过" % p)
            return 1
        cut = s.index(MARK)
        head = s[:cut]
        # import 检查：必须已有 fmt/log/strings/gorm/config
        for need in ["fmt", "log", "strings", "gorm.io/gorm", "go-admin/config"]:
            if need not in head:
                print("ABORT —— %s 缺 import %s" % (p, need))
                return 1
        bak = p + ".bak-a8-" + time.strftime("%Y%m%d%H%M%S")
        shutil.copy2(p, bak)
        io.open(p, "w", encoding="utf-8", newline="").write(head + NEW)
        print("OK  %s\n    备份 %s" % (p.split("backend/")[-1], bak.split("/")[-1]))
    return 0


if __name__ == "__main__":
    sys.exit(main())
