package api_request

import (
	"clickhouse_api_router/config"
	"clickhouse_api_router/model"
	"encoding/json"
	"fmt"
)

func ParseRequest(query string) (changeAddress string, err error) {
	url := "http://25.83.75.207:31001/api/ai_apaas/v1/app/conversation/runs"
	// 打印全局变量是否存成功
	fmt.Println("开始取ConversationId:", config.Appconfig.Api.ConversationId, "RequestId:", config.Appconfig.Api.RequestId)
	var data = model.Parse{
		AppId:          config.Appconfig.Api.AppId,
		ConversationId: config.Appconfig.Api.ConversationId,
		Query:          query,
		Stream:         false,
	}
	if data.AppId == "" || data.ConversationId == "" || data.Query == "" {
		//参数缺失
		return "Error!", fmt.Errorf("参数缺失：data.AppId:%s, data.ConversationId:%s, Query:%s",
			data.AppId, data.ConversationId, data.Query)
	}
	requestBody, err := json.Marshal(data)
	if err != nil {
		fmt.Println(err.Error())
		return "解析JSON遇到错误：", err
	}
	response, err := NormalRequest(url, requestBody)
	if err != nil {
		fmt.Println(err.Error())
	}
	//返回数据的处理
	var result struct {
		Answer string `json:"answer"`
	}
	fmt.Println(string(response))
	err = json.Unmarshal(response, &result)
	fmt.Println("解析结果:", result.Answer)
	return result.Answer, err

}
