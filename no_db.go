package main

import (
	"clickhouse_api_router/api_request"
	"clickhouse_api_router/config"
	"fmt"
	"time"
)

func main() {
	config.InitConfig()
	fmt.Println("会话请求开始")
	// 创建一个定时器，每10分钟触发一次
	ticker := time.NewTicker(10 * time.Minute)
	defer ticker.Stop() // 确保在程序退出时停止ticker

	// 立即执行第一次
	go func() {
		executeSessionRequest()
	}()

	// 定时执行
	go func() {
		for range ticker.C {
			executeSessionRequest()
		}
	}()

	// 数据源请求
	time.Sleep(2 * time.Second)
	fmt.Println("数据源请求开始")
	api_request.NoDBDataSourceRequest()
}

// 将重复代码提取为函数
func executeSessionRequest() {
	response, err := api_request.SessionRequest()
	if err != nil {
		fmt.Println("AI会话请求失败", err.Error())
	}
	fmt.Println("从response里拿ConversationId:", response.ConversationId, "RequestId:", response.RequestId)
	// 把结果存进全局变量中
	config.Appconfig.Api.ConversationId = response.ConversationId
	config.Appconfig.Api.RequestId = response.RequestId
	// 打印全局变量是否存成功
	fmt.Println("开始存ConversationId:", config.Appconfig.Api.ConversationId, "RequestId:", config.Appconfig.Api.RequestId)

}
