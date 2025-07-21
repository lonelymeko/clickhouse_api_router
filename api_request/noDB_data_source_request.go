package api_request

import (
	"clickhouse_api_router/config"
	"clickhouse_api_router/model"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strconv"
	"sync"
	"syscall"
)

func NoDBDataSourceRequest() {

	// 添加控制台输入页码功能
	var lastPage int
	fmt.Println("请输入要开始的页码:")
	var input string
	fmt.Scanln(&input)

	if input != "" {
		// 尝试解析用户输入的页码
		var err error
		lastPage, err = strconv.Atoi(input)
		if err != nil || lastPage < 1 {
			log.Printf("无效的页码输入")
			NoDBDataSourceRequest()
			return
		}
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

	// 打印结果集
	go printData(dataChan, errorChan, doneChan)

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

func printData(dataChan <-chan model.DataModel, errorChan chan<- error, doneChan chan<- bool) {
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
			log.Printf("已存储 %d 条记录", count)
			batch = nil // 清空批次
		}
	}

	// 存储剩余数据
	if len(batch) > 0 {
		log.Printf("最后一批存储 %d 条记录，总计 %d 条", len(batch), count)
	}

	doneChan <- true
}
