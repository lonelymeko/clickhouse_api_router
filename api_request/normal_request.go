package api_request

import (
	"bytes"
	"clickhouse_api_router/config"
	"fmt"
	"io"
	"net/http"
)

func NormalRequest(url string, requestBody []byte) (body []byte, err error) {
	// 创建请求
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(requestBody))
	if err != nil {
		fmt.Println(err.Error())
	}
	// 设置请求头
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", config.Appconfig.Api.Authorization)
	// 发送请求
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println(err.Error())
	}
	// 关闭响应
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			fmt.Println(err.Error())
		}
	}(resp.Body)
	// 读取响应
	body, err = io.ReadAll(resp.Body)
	fmt.Printf("Status: %d\nResponse: %s\n", resp.StatusCode, string(body))
	return body, err
}
