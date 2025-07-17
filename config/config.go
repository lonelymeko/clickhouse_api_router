package config

import (
	"fmt"
	"github.com/spf13/viper"
	"log"
)

type Config struct {
	App struct {
		Name string
		Port string
	}
	Database struct {
		Host     string
		Port     string
		User     string
		Password string
		Name     string
	}
	Api struct {
		Token          string `json:"token"`
		Authorization  string `json:"authorization"`
		Cookie         string `json:"cookie"`
		AppId          string `json:"app_id"`
		DepartmentId   string `json:"department_id"`
		RequestId      string `json:"request_id"`
		ConversationId string `json:"conversation_id"`
		SQL            string `json:"sql"`
	}
}

var Appconfig *Config

func InitConfig() *Config {
	viper.AddConfigPath("./config")
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	err := viper.ReadInConfig() // 读取配置文件
	if err != nil {
		log.Fatalf("Error reading config file： %v\n", err) // 报错并退出程序
	}
	Appconfig = &Config{}
	if err := viper.Unmarshal(Appconfig); err != nil { // 将配置文件内容解析到结构体中
		log.Fatalf("Unable to decode into struct： %v\n", err)
	}
	fmt.Println("config.yml文件加载成功")
	InitDb()
	return Appconfig
}
func (c *Config) GetApiConfig() struct {
	Token, Cookie, AppId string
} {
	return struct {
		Token, Cookie, AppId string
	}{
		c.Api.Token,
		c.Api.Cookie,
		c.Api.AppId,
	}
}
