package main

import (
	"fmt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	dsn := "host=127.0.0.1 port=54329 user=postgres password=postgres dbname=postgres sslmode=disable connect_timeout=5"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil { panic(err) }
	var one int
	if err := db.Raw("SELECT 1").Scan(&one).Error; err != nil { panic(err) }
	fmt.Println("PG 连接成功")
	// 建库（若不存在）
	var cnt int64
	db.Raw("SELECT COUNT(*) FROM pg_database WHERE datname = 'clan_bs'").Scan(&cnt)
	if cnt == 0 {
		if err := db.Exec("CREATE DATABASE clan_bs").Error; err != nil { panic(err) }
		fmt.Println("已创建数据库 clan_bs")
	} else {
		fmt.Println("数据库 clan_bs 已存在")
	}
}
