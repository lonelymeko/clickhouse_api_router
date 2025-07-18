package api_request

import "time"

// 模拟耗时Http请求
func TestParseRequest() (changeAddress string, err error) {
	//sleep 5s 然后返回示例字符串
	time.Sleep(1 * time.Second)
	return "地址改变后的测试用例", nil
}
