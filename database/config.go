package database

import (
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"time"
)

var DB *gorm.DB

func Connect() {
	dsn := "username:password@tcp(host:3306)/example?charset=utf8mb4&parseTime=True&loc=Local"
	var err error
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		panic("failed to connect social database")
	}

	sqlDB, err := db.DB()
	if err != nil {
		panic("failed to get database connection")
	}

	// 设置空闲连接池中的最大连接数
	sqlDB.SetMaxIdleConns(10)

	// 设置到数据库的最大打开连接数
	sqlDB.SetMaxOpenConns(100)

	// 设置连接的最大可重用时间
	sqlDB.SetConnMaxLifetime(time.Hour)

	DB = db
}

func Connect2() {
	dsn := "username:password@tcp(host:3306)/example2?charset=utf8mb4&parseTime=True&loc=Local"
	var err error
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		panic("failed to connect open database")
	}

	sqlDB, err := db.DB()
	if err != nil {
		panic("failed to get database connection")
	}

	// 设置空闲连接池中的最大连接数
	sqlDB.SetMaxIdleConns(10)

	// 设置到数据库的最大打开连接数
	sqlDB.SetMaxOpenConns(100)

	// 设置连接的最大可重用时间
	sqlDB.SetConnMaxLifetime(time.Hour)

	DB = db
}
