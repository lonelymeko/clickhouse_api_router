package api_request

import (
	"bytes"
	"clickhouse_api_router/config"
	"clickhouse_api_router/model"
	"encoding/json"
	"fmt"
	"gorm.io/gorm"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

const (
	batchSize    = 10               // 修改：每批存储的记录数从1000改为10
	maxWorkers   = 5                // 最大并发工作协程数
	maxRetries   = 3                // 最大重试次数
	maxQueueSize = 100              // 任务队列最大大小
	timeout      = 60 * time.Second // 请求超时时间
)

func DataSourceRequest() {
	// 创建数据库连接
	db := config.GetDB()
	if err := db.AutoMigrate(&model.DataModel{}); err != nil {
		log.Fatalf("数据库迁移失败: %v", err)
	}

	// 添加控制台输入页码功能
	var lastPage int
	fmt.Println("请输入要开始的页码(直接回车将从数据库获取最新页码):")
	var input string
	fmt.Scanln(&input)

	if input != "" {
		// 尝试解析用户输入的页码
		var err error
		lastPage, err = strconv.Atoi(input)
		if err != nil || lastPage < 1 {
			log.Printf("无效的页码输入，从数据库获取最新页码")
			lastPage = getLastPageFromDB(db)
		}
	} else {
		// 从数据库获取最新页码
		lastPage = getLastPageFromDB(db)
	}
	log.Printf("从第%d页开始执行", lastPage)

	// 创建信号通道捕获中断
	interruptChan := make(chan os.Signal, 1)
	signal.Notify(interruptChan, os.Interrupt, syscall.SIGTERM)

	// 使用defer确保程序退出时保存当前页码
	defer func() {
		if r := recover(); r != nil {
			log.Printf("程序发生panic: %v", r)
		}
	}()

	// 在goroutine中监听中断信号
	go func() {
		<-interruptChan
		os.Exit(1)
	}()

	if config.Appconfig == nil || config.Appconfig.Api.Token == "" ||
		config.Appconfig.Api.Cookie == "" || config.Appconfig.Api.AppId == "" {
		fmt.Println("请输入token和cookie")
		fmt.Scanln(&config.Appconfig.Api.Token)
		fmt.Scanln(&config.Appconfig.Api.Cookie)
		DataSourceRequest()
		return
	}

	url := "http://25.83.3.13:32005/api/dq/dev/sql/json"

	// 获取第一页数据以确定总页数
	firstPage, err := fetchPageWithRetry(1, url, maxRetries)
	if err != nil {
		log.Fatalf("获取第一页数据失败: %v", err)
	}

	total := firstPage.Total
	pageSize := firstPage.Size
	if pageSize == 0 {
		pageSize = 10 // 默认每页大小
	}

	pages := (total + pageSize - 1) / pageSize // 计算总页数
	log.Printf("总数据量: %d, 每页大小: %d, 总页数: %d", total, pageSize, pages)

	// 创建数据通道和错误通道
	dataChan := make(chan model.DataModel, batchSize*2)
	errorChan := make(chan error, maxWorkers)
	// 创建完成信号通道
	doneChan := make(chan bool)

	// 启动数据存储协程
	go storeData(db, dataChan, errorChan, doneChan)

	// 创建任务通道和结果通道
	taskChan := make(chan int, min(pages-lastPage+1, maxQueueSize))
	resultChan := make(chan model.PageTask, min(pages-lastPage+1, maxQueueSize))

	// 启动工作协程
	var wg sync.WaitGroup
	workers := min(maxWorkers, pages-lastPage+1)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go worker(taskChan, resultChan, &wg, url)
	}

	// 修改任务分发循环，更新当前页码
	go func() {
		for page := lastPage; page <= pages; page++ {
			taskChan <- page
		}
		close(taskChan)
	}()

	// 收集结果
	go func() {
		for task := range resultChan {
			if task.Err != nil {
				errorChan <- fmt.Errorf("第%d页查询失败: %v", task.Page, task.Err)
			} else {
				processPageData(task.Response.Data, dataChan, errorChan)
			}
		}

		// 所有任务完成后关闭通道
		wg.Wait()
		close(resultChan)
		close(dataChan)
	}()

	// 错误处理
	go func() {
		for err := range errorChan {
			log.Printf("错误: %v", err)
		}
	}()

	// 等待所有数据处理完成
	<-doneChan
	log.Println("所有数据处理完成")
}

// 处理单页数据，发送到数据通道
func processPageData(data []model.DataModel, dataChan chan<- model.DataModel, errorChan chan<- error) {
	for _, item := range data {
		retryCount := 0
		sendSuccess := false

		// 重试5次发送数据
		for retryCount < 5 && !sendSuccess {
			select {
			case dataChan <- item:
				sendSuccess = true
			case <-time.After(timeout):
				retryCount++
				if retryCount < 5 {
					errorChan <- fmt.Errorf("数据通道阻塞超时，正在进行第%d次重试", retryCount)
				}
			}
		}

		if !sendSuccess {
			errorChan <- fmt.Errorf("数据发送失败，已超过最大重试次数(5次): %v", item)
		}
	}
}

// 数据存储协程
func storeData(db *gorm.DB, dataChan <-chan model.DataModel, errorChan chan<- error, doneChan chan<- bool) {
	var batch []model.DataModel
	count := 0

	for item := range dataChan {
		address, err := ParseRequest(item.Details)
		if err != nil {
			errorChan <- fmt.Errorf("解析数据失败: %v", err.Error())
			continue
		}
		item.ChangeAddress = address

		batch = append(batch, item)
		//打印 数据
		log.Println("数据已记录:", item)

		count++

		// 达到批次大小时存储
		if len(batch) >= batchSize {
			if err := saveBatch(db, batch); err != nil {
				errorChan <- err
			} else {
				log.Printf("已存储 %d 条记录", count)
			}
			batch = nil // 清空批次
		}
	}

	// 存储剩余数据
	if len(batch) > 0 {
		if err := saveBatch(db, batch); err != nil {
			errorChan <- err
		} else {
			log.Printf("最后一批存储 %d 条记录，总计 %d 条", len(batch), count)
		}
	}

	doneChan <- true
}

// 批量保存数据
func saveBatch(db *gorm.DB, batch []model.DataModel) error {
	tx := db.Begin()
	if tx.Error != nil {
		return tx.Error
	}

	if err := tx.CreateInBatches(batch, batchSize).Error; err != nil { // 这里会自动使用修改后的batchSize值
		tx.Rollback()
		return fmt.Errorf("批量插入失败: %v", err)
	}

	return tx.Commit().Error
}

// 带重试机制的获取页面函数
func fetchPageWithRetry(pageNum int, url string, maxRetries int) (model.PageResponse, error) {
	var lastErr error
	for i := 0; i < maxRetries; i++ {
		response, err := fetchPage(pageNum, url)
		if err == nil {
			return response, nil
		}
		lastErr = err
		time.Sleep(time.Second * time.Duration(i+1)) // 指数退避
	}
	return model.PageResponse{}, fmt.Errorf("超过最大重试次数(%d): %v", maxRetries, lastErr)
}

// worker函数和其他辅助函数保持不变...
func fetchPage(pageNum int, url string) (model.PageResponse, error) {
	request := model.DataSource{
		DsId: "ck",
		Params: struct {
			Page int `json:"page"`
			Size int `json:"size"`
		}{
			Page: pageNum,
			Size: 10,
		},
		ScriptName: "联系方式回传",
		Sql:        config.Appconfig.Api.SQL,
	}

	requestBody, err := json.Marshal(request)
	if err != nil {
		return model.PageResponse{}, fmt.Errorf("JSON编码失败: %v", err)
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(requestBody))
	if err != nil {
		return model.PageResponse{}, fmt.Errorf("创建请求失败: %v", err)
	}

	// 设置请求头
	req.Header.Set("token", config.Appconfig.Api.Token)
	req.Header.Set("cookie", config.Appconfig.Api.Cookie)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println(err.Error())
		fmt.Println("尝试重新输入token和cookie：")
		fmt.Scanln(&config.Appconfig.Api.Token)
		fmt.Scanln(&config.Appconfig.Api.Cookie)
		// 重新调用fetchPage
		fetchPage(pageNum, url)
	}
	// 关闭响应体
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			fmt.Println(err.Error())
		}
	}(resp.Body)

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return model.PageResponse{}, fmt.Errorf("读取响应体失败: %v", err)
	}

	log.Printf("Status: %d\nResponse: %s\n", resp.StatusCode, string(body))
	if resp.StatusCode != http.StatusOK {
		fmt.Printf("API返回错误状态码: %d, 响应: %s", resp.StatusCode, string(body))
	}

	var response model.DataSourceResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return model.PageResponse{}, fmt.Errorf("JSON解析失败: %v, 原始响应: %s", err, string(body))
	}

	// 转换数据格式
	var data []model.DataModel
	for i, item := range response.Data.Data {
		data = append(data, model.DataModel{
			Name:        fmt.Sprintf("记录-%d", (pageNum-1)*response.Data.Meta.Size+i+1),
			Details:     item.Address, // 假设Address是主要数据
			UserId:      item.UserId,
			CurrentPage: pageNum,
		})
	}

	return model.PageResponse{
		Size:  response.Data.Meta.Size,
		Total: response.Data.Meta.Total,
		Page:  pageNum,
		Data:  data,
	}, nil
}

// 工作协程函数
func worker(tasks <-chan int, results chan<- model.PageTask, wg *sync.WaitGroup, url string) {
	defer wg.Done()

	for page := range tasks {
		response, err := fetchPageWithRetry(page, url, 3) // 带重试机制
		results <- model.PageTask{
			Page:     page,
			Response: response,
			Err:      err,
		}
	}
}

// 新增函数：从数据库获取最新页码
func getLastPageFromDB(db *gorm.DB) int {
	var lastPage int
	if err := db.Model(&model.DataModel{}).
		Select("COALESCE(MAX(current_page), 1)").
		Scan(&lastPage).Error; err != nil {
		log.Printf("获取最新页码失败，从第一页开始: %v", err)
		lastPage = 1
	}
	return lastPage
}

// 新增函数：保存当前页码
func saveCurrentPage(logFile string, page int) error {
	data := []byte(fmt.Sprintf("%d", page))
	return os.WriteFile(logFile, data, 0644)
}

// 新增函数：加载上次保存的页码
func loadLastPage(logFile string) int {
	data, err := os.ReadFile(logFile)
	if err != nil {
		return 0
	}
	page, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		return 0
	}
	return page
}
