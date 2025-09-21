package main

import (
	"fmt"
	"runtime"
	"sync"
	"time"
)

// Goroutine 基础学习

// 简单的工作函数
func sayHello(name string) {
	for i := 0; i < 5; i++ {
		fmt.Printf("Hello %s! (%d)\n", name, i+1)
		time.Sleep(100 * time.Millisecond)
	}
}

// 计算密集型任务
func calculateSum(start, end int, result chan<- int) {
	sum := 0
	for i := start; i <= end; i++ {
		sum += i
	}
	result <- sum
}

// 演示 Goroutine 调度
func showGoroutineScheduling() {
	fmt.Println("=== Goroutine 调度演示 ===")

	// 显示当前 CPU 核心数
	fmt.Printf("CPU 核心数: %d\n", runtime.NumCPU())
	fmt.Printf("当前 GOMAXPROCS: %d\n", runtime.GOMAXPROCS(0))

	var wg sync.WaitGroup

	// 启动多个 Goroutine
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < 3; j++ {
				fmt.Printf("Goroutine %d: 任务 %d 在 CPU %d 上执行\n",
					id, j, runtime.NumCPU())
				time.Sleep(50 * time.Millisecond)
			}
		}(i)
	}

	wg.Wait()
}

// 演示 Goroutine 泄漏问题
func demonstrateGoroutineLeak() {
	fmt.Println("\n=== Goroutine 泄漏演示 ===")

	fmt.Printf("启动前 Goroutine 数量: %d\n", runtime.NumGoroutine())

	// 创建一个会泄漏的 Goroutine
	go func() {
		// 这个 Goroutine 会永远阻塞
		select {} // 永远等待
	}()

	time.Sleep(100 * time.Millisecond)
	fmt.Printf("启动后 Goroutine 数量: %d\n", runtime.NumGoroutine())

	// 正确的做法：使用 context 或 channel 来控制 Goroutine 的生命周期
	done := make(chan bool)
	go func() {
		select {
		case <-done:
			fmt.Println("Goroutine 正常退出")
			return
		case <-time.After(2 * time.Second):
			fmt.Println("Goroutine 超时退出")
			return
		}
	}()

	time.Sleep(500 * time.Millisecond)
	done <- true
	time.Sleep(100 * time.Millisecond)
	fmt.Printf("清理后 Goroutine 数量: %d\n", runtime.NumGoroutine())
}

// 并发计算示例
func concurrentCalculation() {
	fmt.Println("\n=== 并发计算示例 ===")

	const (
		totalNumbers = 1000000
		numWorkers   = 4
	)

	start := time.Now()

	// 串行计算
	serialSum := 0
	for i := 1; i <= totalNumbers; i++ {
		serialSum += i
	}
	serialTime := time.Since(start)

	// 并发计算
	start = time.Now()
	results := make(chan int, numWorkers)
	chunkSize := totalNumbers / numWorkers

	for i := 0; i < numWorkers; i++ {
		startNum := i*chunkSize + 1
		endNum := (i + 1) * chunkSize
		if i == numWorkers-1 {
			endNum = totalNumbers // 确保最后一个 worker 处理剩余的数字
		}

		go calculateSum(startNum, endNum, results)
	}

	concurrentSum := 0
	for i := 0; i < numWorkers; i++ {
		concurrentSum += <-results
	}
	concurrentTime := time.Since(start)

	fmt.Printf("串行计算结果: %d, 耗时: %v\n", serialSum, serialTime)
	fmt.Printf("并发计算结果: %d, 耗时: %v\n", concurrentSum, concurrentTime)
	fmt.Printf("加速比: %.2fx\n", float64(serialTime)/float64(concurrentTime))
}

// 演示不同类型的 Goroutine
func demonstrateGoroutineTypes() {
	fmt.Println("\n=== 不同类型的 Goroutine ===")

	var wg sync.WaitGroup

	// 1. 普通函数 Goroutine
	wg.Add(1)
	go func() {
		defer wg.Done()
		sayHello("普通函数")
	}()

	// 2. 匿名函数 Goroutine
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 3; i++ {
			fmt.Printf("匿名函数: %d\n", i)
			time.Sleep(100 * time.Millisecond)
		}
	}()

	// 3. 带参数的匿名函数 Goroutine
	message := "带参数的匿名函数"
	wg.Add(1)
	go func(msg string) {
		defer wg.Done()
		fmt.Printf("%s: 开始执行\n", msg)
		time.Sleep(200 * time.Millisecond)
		fmt.Printf("%s: 执行完成\n", msg)
	}(message)

	// 4. 方法 Goroutine
	counter := &Counter{}
	wg.Add(1)
	go func() {
		defer wg.Done()
		counter.Count(5)
	}()

	wg.Wait()
}

// 计数器结构体
type Counter struct {
	value int
	mutex sync.Mutex
}

func (c *Counter) Count(times int) {
	for i := 0; i < times; i++ {
		c.mutex.Lock()
		c.value++
		fmt.Printf("计数器值: %d\n", c.value)
		c.mutex.Unlock()
		time.Sleep(100 * time.Millisecond)
	}
}

// 演示 Goroutine 的错误处理
func demonstrateErrorHandling() {
	fmt.Println("\n=== Goroutine 错误处理 ===")

	// 使用 channel 传递错误
	errorChan := make(chan error, 1)
	resultChan := make(chan int, 1)

	go func() {
		// 模拟可能出错的操作
		time.Sleep(100 * time.Millisecond)

		// 随机决定是否出错
		if time.Now().UnixNano()%2 == 0 {
			errorChan <- fmt.Errorf("模拟的错误")
			return
		}

		resultChan <- 42
	}()

	select {
	case err := <-errorChan:
		fmt.Printf("Goroutine 发生错误: %v\n", err)
	case result := <-resultChan:
		fmt.Printf("Goroutine 成功返回: %d\n", result)
	case <-time.After(1 * time.Second):
		fmt.Println("Goroutine 超时")
	}
}

// 演示 panic 在 Goroutine 中的处理
func demonstratePanicHandling() {
	fmt.Println("\n=== Goroutine Panic 处理 ===")

	var wg sync.WaitGroup

	// 启动一个可能 panic 的 Goroutine
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer func() {
			if r := recover(); r != nil {
				fmt.Printf("捕获到 panic: %v\n", r)
			}
		}()

		fmt.Println("Goroutine 开始执行")
		panic("模拟的 panic")
		fmt.Println("这行代码不会执行")
	}()

	// 启动一个正常的 Goroutine
	wg.Add(1)
	go func() {
		defer wg.Done()
		fmt.Println("正常的 Goroutine 执行完成")
	}()

	wg.Wait()
	fmt.Println("所有 Goroutine 执行完成")
}

func main() {
	fmt.Println("=== Goroutine 基础学习 ===")

	// 1. 基本 Goroutine 使用
	fmt.Println("1. 基本 Goroutine 使用")

	// 启动 Goroutine
	go sayHello("Alice")
	go sayHello("Bob")

	// 主 Goroutine 也做一些工作
	sayHello("Main")

	// 等待一段时间让其他 Goroutine 完成
	time.Sleep(1 * time.Second)

	// 2. 演示不同类型的 Goroutine
	demonstrateGoroutineTypes()

	// 3. Goroutine 调度演示
	showGoroutineScheduling()

	// 4. 并发计算示例
	concurrentCalculation()

	// 5. 错误处理
	demonstrateErrorHandling()

	// 6. Panic 处理
	demonstratePanicHandling()

	// 7. Goroutine 泄漏演示
	demonstrateGoroutineLeak()

	fmt.Println("\n=== Goroutine 学习完成 ===")

	// 最终的 Goroutine 数量检查
	fmt.Printf("程序结束时 Goroutine 数量: %d\n", runtime.NumGoroutine())
}
