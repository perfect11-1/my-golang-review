package main

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// Context 包学习

// 基本 Context 使用
func basicContextUsage() {
	fmt.Println("=== 基本 Context 使用 ===")

	// 1. 背景 Context
	ctx := context.Background()
	fmt.Printf("背景 Context: %v\n", ctx)

	// 2. TODO Context
	todoCtx := context.TODO()
	fmt.Printf("TODO Context: %v\n", todoCtx)

	// 3. 带值的 Context
	valueCtx := context.WithValue(ctx, "userID", 12345)
	valueCtx = context.WithValue(valueCtx, "userName", "Alice")

	// 从 Context 中获取值
	if userID := valueCtx.Value("userID"); userID != nil {
		fmt.Printf("用户ID: %v\n", userID)
	}

	if userName := valueCtx.Value("userName"); userName != nil {
		fmt.Printf("用户名: %v\n", userName)
	}

	// 获取不存在的值
	if email := valueCtx.Value("email"); email == nil {
		fmt.Println("邮箱信息不存在")
	}
}

// 超时 Context
func timeoutContext() {
	fmt.Println("\n=== 超时 Context ===")

	// 创建带超时的 Context
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel() // 确保释放资源

	// 启动一个可能超时的操作
	go func() {
		select {
		case <-time.After(1 * time.Second):
			fmt.Println("操作在超时前完成")
		case <-ctx.Done():
			fmt.Printf("操作被取消: %v\n", ctx.Err())
		}
	}()

	// 启动另一个会超时的操作
	go func() {
		select {
		case <-time.After(3 * time.Second):
			fmt.Println("这个操作不会完成")
		case <-ctx.Done():
			fmt.Printf("长时间操作被取消: %v\n", ctx.Err())
		}
	}()

	time.Sleep(2500 * time.Millisecond)
}

// 截止时间 Context
func deadlineContext() {
	fmt.Println("\n=== 截止时间 Context ===")

	// 设置截止时间为1秒后
	deadline := time.Now().Add(1 * time.Second)
	ctx, cancel := context.WithDeadline(context.Background(), deadline)
	defer cancel()

	// 检查截止时间
	if dl, ok := ctx.Deadline(); ok {
		fmt.Printf("截止时间: %v\n", dl.Format("15:04:05.000"))
	}

	// 执行操作
	select {
	case <-time.After(500 * time.Millisecond):
		fmt.Println("操作在截止时间前完成")
	case <-ctx.Done():
		fmt.Printf("操作超过截止时间: %v\n", ctx.Err())
	}

	// 等待 Context 过期
	<-ctx.Done()
	fmt.Printf("Context 已过期: %v\n", ctx.Err())
}

// 取消 Context
func cancelContext() {
	fmt.Println("\n=== 取消 Context ===")

	ctx, cancel := context.WithCancel(context.Background())

	var wg sync.WaitGroup

	// 启动多个工作 Goroutine
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go worker(ctx, i, &wg)
	}

	// 让工作运行一段时间
	time.Sleep(2 * time.Second)

	// 取消所有工作
	fmt.Println("取消所有工作...")
	cancel()

	// 等待所有工作完成
	wg.Wait()
	fmt.Println("所有工作已停止")
}

func worker(ctx context.Context, id int, wg *sync.WaitGroup) {
	defer wg.Done()

	for {
		select {
		case <-ctx.Done():
			fmt.Printf("工作者 %d 收到取消信号: %v\n", id, ctx.Err())
			return
		default:
			// 模拟工作
			fmt.Printf("工作者 %d 正在工作...\n", id)
			time.Sleep(500 * time.Millisecond)
		}
	}
}

// HTTP 请求模拟
func simulateHTTPRequest(ctx context.Context, url string) error {
	// 模拟网络请求延迟
	delay := time.Duration(rand.Intn(3000)+500) * time.Millisecond

	fmt.Printf("开始请求 %s (预计耗时: %v)\n", url, delay)

	select {
	case <-time.After(delay):
		fmt.Printf("请求 %s 成功完成\n", url)
		return nil
	case <-ctx.Done():
		fmt.Printf("请求 %s 被取消: %v\n", url, ctx.Err())
		return ctx.Err()
	}
}

// 并发 HTTP 请求示例
func concurrentHTTPRequests() {
	fmt.Println("\n=== 并发 HTTP 请求示例 ===")

	urls := []string{
		"https://api.example.com/users",
		"https://api.example.com/posts",
		"https://api.example.com/comments",
		"https://api.example.com/photos",
	}

	// 设置总超时时间
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	var wg sync.WaitGroup

	for _, url := range urls {
		wg.Add(1)
		go func(u string) {
			defer wg.Done()
			simulateHTTPRequest(ctx, u)
		}(url)
	}

	wg.Wait()
}

// 数据库查询模拟
func simulateDBQuery(ctx context.Context, query string) ([]string, error) {
	// 模拟数据库查询延迟
	delay := time.Duration(rand.Intn(2000)+500) * time.Millisecond

	fmt.Printf("执行查询: %s (预计耗时: %v)\n", query, delay)

	select {
	case <-time.After(delay):
		results := []string{"结果1", "结果2", "结果3"}
		fmt.Printf("查询 '%s' 完成，返回 %d 条结果\n", query, len(results))
		return results, nil
	case <-ctx.Done():
		fmt.Printf("查询 '%s' 被取消: %v\n", query, ctx.Err())
		return nil, ctx.Err()
	}
}

// 数据库操作示例
func databaseOperations() {
	fmt.Println("\n=== 数据库操作示例 ===")

	// 为每个查询设置不同的超时时间
	queries := []struct {
		sql     string
		timeout time.Duration
	}{
		{"SELECT * FROM users", 1 * time.Second},
		{"SELECT * FROM orders WHERE date > '2023-01-01'", 3 * time.Second},
		{"SELECT COUNT(*) FROM products", 500 * time.Millisecond},
	}

	var wg sync.WaitGroup

	for _, q := range queries {
		wg.Add(1)
		go func(query string, timeout time.Duration) {
			defer wg.Done()

			ctx, cancel := context.WithTimeout(context.Background(), timeout)
			defer cancel()

			results, err := simulateDBQuery(ctx, query)
			if err != nil {
				fmt.Printf("查询失败: %v\n", err)
			} else {
				fmt.Printf("查询成功，结果: %v\n", results)
			}
		}(q.sql, q.timeout)
	}

	wg.Wait()
}

// Context 传递示例
func contextPropagation() {
	fmt.Println("\n=== Context 传递示例 ===")

	// 创建根 Context 并添加用户信息
	ctx := context.WithValue(context.Background(), "userID", "user123")
	ctx = context.WithValue(ctx, "requestID", "req456")

	// 添加超时
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	// 调用服务层
	serviceLayer(ctx)
}

func serviceLayer(ctx context.Context) {
	userID := ctx.Value("userID")
	requestID := ctx.Value("requestID")

	fmt.Printf("服务层 - 用户ID: %v, 请求ID: %v\n", userID, requestID)

	// 调用数据访问层
	dataAccessLayer(ctx)
}

func dataAccessLayer(ctx context.Context) {
	userID := ctx.Value("userID")
	requestID := ctx.Value("requestID")

	fmt.Printf("数据访问层 - 用户ID: %v, 请求ID: %v\n", userID, requestID)

	// 模拟数据库操作
	select {
	case <-time.After(1 * time.Second):
		fmt.Println("数据库操作完成")
	case <-ctx.Done():
		fmt.Printf("数据库操作被取消: %v\n", ctx.Err())
	}
}

// 管道处理示例
func pipelineWithContext() {
	fmt.Println("\n=== 带 Context 的管道处理 ===")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// 创建数据源
	numbers := generateNumbersWithContext(ctx, 1, 20)

	// 第一阶段：平方
	squares := squareWithContext(ctx, numbers)

	// 第二阶段：过滤
	filtered := filterWithContext(ctx, squares, func(n int) bool {
		return n%4 == 0 // 只保留能被4整除的数
	})

	// 消费结果
	for result := range filtered {
		fmt.Printf("管道结果: %d\n", result)
	}
}

func generateNumbersWithContext(ctx context.Context, start, end int) <-chan int {
	output := make(chan int)
	go func() {
		defer close(output)
		for i := start; i <= end; i++ {
			select {
			case output <- i:
				time.Sleep(100 * time.Millisecond) // 模拟处理时间
			case <-ctx.Done():
				fmt.Println("数字生成被取消")
				return
			}
		}
	}()
	return output
}

func squareWithContext(ctx context.Context, input <-chan int) <-chan int {
	output := make(chan int)
	go func() {
		defer close(output)
		for {
			select {
			case num, ok := <-input:
				if !ok {
					return
				}
				select {
				case output <- num * num:
				case <-ctx.Done():
					fmt.Println("平方计算被取消")
					return
				}
			case <-ctx.Done():
				fmt.Println("平方计算被取消")
				return
			}
		}
	}()
	return output
}

func filterWithContext(ctx context.Context, input <-chan int, predicate func(int) bool) <-chan int {
	output := make(chan int)
	go func() {
		defer close(output)
		for {
			select {
			case num, ok := <-input:
				if !ok {
					return
				}
				if predicate(num) {
					select {
					case output <- num:
					case <-ctx.Done():
						fmt.Println("过滤操作被取消")
						return
					}
				}
			case <-ctx.Done():
				fmt.Println("过滤操作被取消")
				return
			}
		}
	}()
	return output
}

// Context 最佳实践
func contextBestPractices() {
	fmt.Println("\n=== Context 最佳实践 ===")

	fmt.Println("1. 总是将 Context 作为第一个参数传递")
	fmt.Println("2. 不要将 Context 存储在结构体中")
	fmt.Println("3. 不要传递 nil Context，使用 context.TODO()")
	fmt.Println("4. Context 的值应该用于请求范围的数据，不要用于可选参数")
	fmt.Println("5. 同一个 Context 可以传递给多个 Goroutine")
	fmt.Println("6. Context 是并发安全的")
	fmt.Println("7. 取消 Context 会取消所有派生的 Context")
}

func main() {
	fmt.Println("=== Context 包学习 ===")

	// 设置随机种子
	rand.Seed(time.Now().UnixNano())

	// 1. 基本 Context 使用
	basicContextUsage()

	// 2. 超时 Context
	timeoutContext()

	// 3. 截止时间 Context
	deadlineContext()

	// 4. 取消 Context
	cancelContext()

	// 5. 并发 HTTP 请求
	concurrentHTTPRequests()

	// 6. 数据库操作
	databaseOperations()

	// 7. Context 传递
	contextPropagation()

	// 8. 带 Context 的管道处理
	pipelineWithContext()

	// 9. 最佳实践
	contextBestPractices()

	fmt.Println("\n=== Context 学习完成 ===")
}
