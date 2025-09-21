package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// Channel 通信学习

// 基本 Channel 操作
func basicChannelOperations() {
	fmt.Println("=== 基本 Channel 操作 ===")

	// 1. 创建无缓冲 Channel
	ch := make(chan string)

	// 启动一个 Goroutine 发送数据
	go func() {
		time.Sleep(1 * time.Second)
		ch <- "Hello from Goroutine!"
	}()

	// 主 Goroutine 接收数据
	message := <-ch
	fmt.Printf("接收到消息: %s\n", message)

	// 2. 创建有缓冲 Channel
	bufferedCh := make(chan int, 3)

	// 发送数据到缓冲 Channel
	bufferedCh <- 1
	bufferedCh <- 2
	bufferedCh <- 3

	fmt.Printf("缓冲 Channel 长度: %d, 容量: %d\n", len(bufferedCh), cap(bufferedCh))

	// 接收数据
	for i := 0; i < 3; i++ {
		value := <-bufferedCh
		fmt.Printf("从缓冲 Channel 接收: %d\n", value)
	}
}

// Channel 方向性
func channelDirections() {
	fmt.Println("\n=== Channel 方向性 ===")

	ch := make(chan string, 1)

	// 只发送的 Channel
	go sendOnly(ch)

	// 只接收的 Channel
	go receiveOnly(ch)

	time.Sleep(1 * time.Second)
}

func sendOnly(ch chan<- string) {
	ch <- "单向发送"
}

func receiveOnly(ch <-chan string) {
	message := <-ch
	fmt.Printf("单向接收: %s\n", message)
}

// select 语句
func selectStatement() {
	fmt.Println("\n=== select 语句 ===")

	ch1 := make(chan string)
	ch2 := make(chan string)

	// 启动两个 Goroutine
	go func() {
		time.Sleep(1 * time.Second)
		ch1 <- "来自 Channel 1"
	}()

	go func() {
		time.Sleep(2 * time.Second)
		ch2 <- "来自 Channel 2"
	}()

	// 使用 select 等待多个 Channel
	for i := 0; i < 2; i++ {
		select {
		case msg1 := <-ch1:
			fmt.Printf("接收到: %s\n", msg1)
		case msg2 := <-ch2:
			fmt.Printf("接收到: %s\n", msg2)
		case <-time.After(3 * time.Second):
			fmt.Println("超时!")
		}
	}
}

// 非阻塞 Channel 操作
func nonBlockingChannelOps() {
	fmt.Println("\n=== 非阻塞 Channel 操作 ===")

	ch := make(chan string, 1)

	// 非阻塞发送
	select {
	case ch <- "非阻塞发送":
		fmt.Println("成功发送")
	default:
		fmt.Println("Channel 已满，发送失败")
	}

	// 非阻塞接收
	select {
	case message := <-ch:
		fmt.Printf("非阻塞接收: %s\n", message)
	default:
		fmt.Println("Channel 为空，接收失败")
	}

	// 再次尝试非阻塞接收
	select {
	case message := <-ch:
		fmt.Printf("非阻塞接收: %s\n", message)
	default:
		fmt.Println("Channel 为空，接收失败")
	}
}

// Channel 关闭
func channelClosing() {
	fmt.Println("\n=== Channel 关闭 ===")

	ch := make(chan int, 5)

	// 发送数据
	go func() {
		for i := 1; i <= 5; i++ {
			ch <- i
			fmt.Printf("发送: %d\n", i)
		}
		close(ch) // 关闭 Channel
		fmt.Println("Channel 已关闭")
	}()

	// 接收数据直到 Channel 关闭
	for {
		value, ok := <-ch
		if !ok {
			fmt.Println("Channel 已关闭，退出接收循环")
			break
		}
		fmt.Printf("接收: %d\n", value)
	}

	// 使用 range 遍历 Channel
	fmt.Println("\n使用 range 遍历 Channel:")
	ch2 := make(chan string, 3)

	go func() {
		fruits := []string{"苹果", "香蕉", "橙子"}
		for _, fruit := range fruits {
			ch2 <- fruit
		}
		close(ch2)
	}()

	for fruit := range ch2 {
		fmt.Printf("水果: %s\n", fruit)
	}
}

// 生产者-消费者模式
func producerConsumerPattern() {
	fmt.Println("\n=== 生产者-消费者模式 ===")

	const (
		numProducers = 2
		numConsumers = 3
		numItems     = 10
	)

	jobs := make(chan int, 5)
	results := make(chan int, 5)

	var wg sync.WaitGroup

	// 启动生产者
	for i := 0; i < numProducers; i++ {
		wg.Add(1)
		go producer(i, jobs, &wg, numItems/numProducers)
	}

	// 启动消费者
	for i := 0; i < numConsumers; i++ {
		go consumer(i, jobs, results)
	}

	// 等待所有生产者完成
	go func() {
		wg.Wait()
		close(jobs)
	}()

	// 收集结果
	for i := 0; i < numItems; i++ {
		result := <-results
		fmt.Printf("处理结果: %d\n", result)
	}
}

func producer(id int, jobs chan<- int, wg *sync.WaitGroup, numJobs int) {
	defer wg.Done()
	for i := 0; i < numJobs; i++ {
		job := id*100 + i
		jobs <- job
		fmt.Printf("生产者 %d 生产任务: %d\n", id, job)
		time.Sleep(100 * time.Millisecond)
	}
}

func consumer(id int, jobs <-chan int, results chan<- int) {
	for job := range jobs {
		fmt.Printf("消费者 %d 开始处理任务: %d\n", id, job)
		time.Sleep(200 * time.Millisecond) // 模拟处理时间
		results <- job * 2                 // 处理结果
		fmt.Printf("消费者 %d 完成任务: %d\n", id, job)
	}
}

// Channel 超时模式
func channelTimeout() {
	fmt.Println("\n=== Channel 超时模式 ===")

	ch := make(chan string)

	// 启动一个慢速的 Goroutine
	go func() {
		time.Sleep(2 * time.Second)
		ch <- "慢速响应"
	}()

	// 设置超时
	select {
	case message := <-ch:
		fmt.Printf("接收到: %s\n", message)
	case <-time.After(1 * time.Second):
		fmt.Println("操作超时!")
	}
}

// 扇入模式 (Fan-in)
func fanInPattern() {
	fmt.Println("\n=== 扇入模式 (Fan-in) ===")

	// 创建两个输入 Channel
	input1 := make(chan string)
	input2 := make(chan string)

	// 启动两个数据源
	go func() {
		for i := 0; i < 5; i++ {
			input1 <- fmt.Sprintf("源1-数据%d", i)
			time.Sleep(100 * time.Millisecond)
		}
		close(input1)
	}()

	go func() {
		for i := 0; i < 5; i++ {
			input2 <- fmt.Sprintf("源2-数据%d", i)
			time.Sleep(150 * time.Millisecond)
		}
		close(input2)
	}()

	// 扇入：合并多个 Channel
	output := fanIn(input1, input2)

	// 接收合并后的数据
	for data := range output {
		fmt.Printf("扇入接收: %s\n", data)
	}
}

func fanIn(inputs ...<-chan string) <-chan string {
	output := make(chan string)
	var wg sync.WaitGroup

	// 为每个输入 Channel 启动一个 Goroutine
	for _, input := range inputs {
		wg.Add(1)
		go func(ch <-chan string) {
			defer wg.Done()
			for data := range ch {
				output <- data
			}
		}(input)
	}

	// 等待所有输入完成后关闭输出 Channel
	go func() {
		wg.Wait()
		close(output)
	}()

	return output
}

// 扇出模式 (Fan-out)
func fanOutPattern() {
	fmt.Println("\n=== 扇出模式 (Fan-out) ===")

	input := make(chan int)

	// 数据源
	go func() {
		for i := 1; i <= 10; i++ {
			input <- i
		}
		close(input)
	}()

	// 扇出：将数据分发到多个处理器
	const numWorkers = 3
	outputs := make([]<-chan int, numWorkers)

	for i := 0; i < numWorkers; i++ {
		outputs[i] = worker(i, input)
	}

	// 收集所有处理器的结果
	for i := 0; i < numWorkers; i++ {
		for result := range outputs[i] {
			fmt.Printf("工作器结果: %d\n", result)
		}
	}
}

func worker(id int, input <-chan int) <-chan int {
	output := make(chan int)
	go func() {
		defer close(output)
		for data := range input {
			// 模拟处理
			result := data * data
			fmt.Printf("工作器 %d 处理 %d -> %d\n", id, data, result)
			output <- result
			time.Sleep(100 * time.Millisecond)
		}
	}()
	return output
}

// Pipeline 模式
func pipelinePattern() {
	fmt.Println("\n=== Pipeline 模式 ===")

	// 创建数据源
	numbers := generateNumbers(1, 10)

	// 第一阶段：平方
	squares := square(numbers)

	// 第二阶段：过滤偶数
	evens := filterEven(squares)

	// 第三阶段：转换为字符串
	strings := toString(evens)

	// 输出最终结果
	for str := range strings {
		fmt.Printf("Pipeline 结果: %s\n", str)
	}
}

func generateNumbers(start, end int) <-chan int {
	output := make(chan int)
	go func() {
		defer close(output)
		for i := start; i <= end; i++ {
			output <- i
		}
	}()
	return output
}

func square(input <-chan int) <-chan int {
	output := make(chan int)
	go func() {
		defer close(output)
		for num := range input {
			output <- num * num
		}
	}()
	return output
}

func filterEven(input <-chan int) <-chan int {
	output := make(chan int)
	go func() {
		defer close(output)
		for num := range input {
			if num%2 == 0 {
				output <- num
			}
		}
	}()
	return output
}

func toString(input <-chan int) <-chan string {
	output := make(chan string)
	go func() {
		defer close(output)
		for num := range input {
			output <- fmt.Sprintf("数字: %d", num)
		}
	}()
	return output
}

func main() {
	fmt.Println("=== Channel 通信学习 ===")

	// 设置随机种子
	rand.Seed(time.Now().UnixNano())

	// 1. 基本 Channel 操作
	basicChannelOperations()

	// 2. Channel 方向性
	channelDirections()

	// 3. select 语句
	selectStatement()

	// 4. 非阻塞操作
	nonBlockingChannelOps()

	// 5. Channel 关闭
	channelClosing()

	// 6. 生产者-消费者模式
	producerConsumerPattern()

	// 7. 超时模式
	channelTimeout()

	// 8. 扇入模式
	fanInPattern()

	// 9. 扇出模式
	fanOutPattern()

	// 10. Pipeline 模式
	pipelinePattern()

	fmt.Println("\n=== Channel 学习完成 ===")
}
