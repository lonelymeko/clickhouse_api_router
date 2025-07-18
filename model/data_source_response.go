package model

type DataSourceResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    struct {
		Meta struct {
			Title string `json:"title"`
			Total int    `json:"total"`
			Size  int    `json:"size"`
		} `json:"meta"`
		Data []struct {
			//TODO Address转换的json需根据实际情况修改，建议在yml把SQL字段取个别名address，然后这里也改成address
			Address string `json:"address"`
			UserId  string `json:"user_id"`
		} `json:"data"`
	} `json:"data"`
}

// PageTask 分页任务结构
type PageTask struct {
	Page     int
	Response PageResponse
	Err      error
}

// PageResponse 分页响应结构体
type PageResponse struct {
	Size  int         `json:"size"`  // 每页大小
	Total int         `json:"total"` // 总数据量
	Page  int         `json:"page"`  // 当前页码
	Data  []DataModel `json:"data"`  // 实际数据
}

// DataModel 存入数据库 DTO
type DataModel struct {
	ID            uint   `json:"id" gorm:"primaryKey"`
	Name          string `json:"name"`
	UserId        string `json:"user_id"`
	Details       string `json:"details"`
	ChangeAddress string `json:"change_address"`
	CurrentPage   int    `json:"current_page"`
}
