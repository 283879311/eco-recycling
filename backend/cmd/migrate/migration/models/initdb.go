package models

import (
	"fmt"
	"go-admin/common/global"
	"go-admin/config"
	"log"
	"strings"

	"gorm.io/gorm"
)

func InitDb(db *gorm.DB) (err error) {
	filePath := "config/db.sql"
	if global.Dialect == "postgres" {
		filePath := "config/db.sql"
		if err = ExecSql(db, filePath); err != nil {
			return err
		}
		filePath = "config/pg.sql"
		err = ExecSql(db, filePath)
	} else if global.Dialect == "mysql" {
		filePath = "config/db-begin-mysql.sql"
		if err = ExecSql(db, filePath); err != nil {
			return err
		}
		filePath = "config/db.sql"
		if err = ExecSql(db, filePath); err != nil {
			return err
		}
		filePath = "config/db-end-mysql.sql"
		err = ExecSql(db, filePath)
	} else {
		err = ExecSql(db, filePath)
	}
	return err
}

func ExecSql(db *gorm.DB, filePath string) error {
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
	for _, line := range strings.Split(raw, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "--") {
			continue
		}
		b.WriteString(line)
		b.WriteString("\n")
	}

	for _, stmt := range strings.Split(b.String(), ";") {
		stmt = strings.TrimSpace(strings.ReplaceAll(stmt, "\n", " "))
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
	s := strings.ReplaceAll(string(contents), "\r\n", "\n")
	fmt.Printf("seed script %s: %d bytes\n", filePath, len(s))
	return s, nil
}
