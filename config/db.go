package config

import (
	"fmt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"time"
)

func InitDb() {
	dsn := Appconfig.Database.User + ":" + Appconfig.Database.Password + "@tcp(" + Appconfig.Database.Host + ":" + Appconfig.Database.Port + ")/" + Appconfig.Database.Name + "?charset=utf8&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		fmt.Println("Error connecting to database: %v\n", err)
		fmt.Println("请输入MySQL用户名、密码、数据库名称：")
		fmt.Scanln(&Appconfig.Database.User)
		fmt.Scanln(&Appconfig.Database.Password)
		fmt.Scanln(&Appconfig.Database.Name)
		InitDb()
		return
	}
	sqlDB, err := db.DB()
	if err != nil {
		fmt.Println("Error connecting to database: %v\n", err)
	}
	sqlDB.SetMaxOpenConns(10)                    // 设置最大打开连接数
	sqlDB.SetMaxIdleConns(5)                     // 设置最大空闲连接数
	sqlDB.SetConnMaxLifetime(time.Hour * 24 * 7) // 设置连接最大生命周期
	fmt.Println("Database connected successfully:", Appconfig.Database.Name)
	dbInstance = db
}

var dbInstance *gorm.DB

func GetDB() *gorm.DB {
	return dbInstance
}
