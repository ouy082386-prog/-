package db

import (
	"database/sql"
	"log"

	_ "github.com/go-sql-driver/mysql"
)

var DB *sql.DB

func Init() {
	var err error

	DB, err = sql.Open("mysql", "root:123456@tcp(127.0.0.1:3306)/jizhang?charset=utf8mb4")
	if err != nil {
		log.Fatal(err)
	}

	if err = DB.Ping(); err != nil {
		log.Fatal(err)
	}

	log.Println("✅ 数据库连接成功")
}