package api_request

import (
	"clickhouse_api_router/config"
	"clickhouse_api_router/model"
	"encoding/json"
	"fmt"
)

func SessionRequest() (response model.ConversationResponse, err error) {
	url := "http://25.83.75.207:31001/api/ai_apaas/v1/app/conversation"
	// 请求体
	var data model.DataQuerySession
	data.AppId = config.Appconfig.Api.AppId
	data.DepartmentId = config.Appconfig.Api.DepartmentId
	requestBody, _ := json.Marshal(data)
	request, err := NormalRequest(url, requestBody)
	if err != nil {
		fmt.Println(err.Error())
	}

	fmt.Println("会话响应：", string(request))

	return response, err

}
