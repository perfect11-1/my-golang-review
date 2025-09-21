package main

import (
	"fmt"
	"math/rand"
	"sync"
	"sync/atomic"
	"time"
)

// 同步原语学习

// 全局变量用于演示
var (
	counter   int64
	sharedMap = make(map[string]int)
	mapMutex  sync.RWMutex
	onceData  string
	onceFlag  sync.Once
)

// Mutex 互斥锁演示
func mutexDemo() {
	fmt.Println("=== Mutex 互斥锁演示 ===")

	var (
		count int
		mutex sync.Mutex
		wg    sync.WaitGroup
	)

	// 不安全的并发操作
	fmt.Println("1. 不安全的并发操作:")
	unsafeCount := 0
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			unsafeCount++ // 竞态条件
		}()
	}
	wg.Wait()
	fmt.Printf("不安全计数结果: %d (期望: 1000)\n", unsafeCount)

	// 安全的并发操作
	fmt.Println("\n2. 使用 Mutex 的安全操作:")
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mutex.Lock()
			count++
			mutex.Unlock()
		}()
	}
	wg.Wait()
	fmt.Printf("安全计数结果: %d (期望: 1000)\n", count)
}

// RWMutex 读写锁演示
func rwMutexDemo() {
	fmt.Println("\n=== RWMutex 读写锁演示 ===")

	var wg sync.WaitGroup

	// 启动多个读者
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go reader(i, &wg)
	}

	// 启动多个写者
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go writer(i, &wg)
	}

	wg.Wait()

	// 显示最终结果
	mapMutex.RLock()
	fmt.Println("最终的共享映射:")
	for key, value := range sharedMap {
		fmt.Printf("  %s: %d\n", key, value)
	}
	mapMutex.RUnlock()
}

func reader(id int, wg *sync.WaitGroup) {
	defer wg.Done()

	for i := 0; i < 3; i++ {
		mapMutex.RLock()
		fmt.Printf("读者 %d: 读取映射，当前大小: %d\n", id, len(sharedMap))
		time.Sleep(100 * time.Millisecond)
		mapMutex.RUnlock()

		time.Sleep(50 * time.Millisecond)
	}
}

func writer(id int, wg *sync.WaitGroup) {
	defer wg.Done()

	for i := 0; i < 2; i++ {
		key := fmt.Sprintf("writer_%d_item_%d", id, i)
		value := rand.Intn(100)

		mapMutex.Lock()
		sharedMap[key] = value
		fmt.Printf("写者 %d: 写入 %s = %d\n", id, key, value)
		time.Sleep(200 * time.Millisecond)
		mapMutex.Unlock()

		time.Sleep(100 * time.Millisecond)
	}
}

// WaitGroup 等待组演示
func waitGroupDemo() {
	fmt.Println("\n=== WaitGroup 等待组演示 ===")

	var wg sync.WaitGroup

	tasks := []string{"任务A", "任务B", "任务C", "任务D", "任务E"}

	fmt.Println("开始执行任务...")
	start := time.Now()

	for i, task := range tasks {
		wg.Add(1)
		go func(id int, taskName string) {
			defer wg.Done()

			// 模拟任务执行时间
			duration := time.Duration(rand.Intn(1000)+500) * time.Millisecond
			fmt.Printf("任务 %d (%s) 开始执行，预计耗时: %v\n", id, taskName, duration)

			time.Sleep(duration)

			fmt.Printf("任务 %d (%s) 执行完成\n", id, taskName)
		}(i+1, task)
	}

	// 等待所有任务完成
	wg.Wait()

	elapsed := time.Since(start)
	fmt.Printf("所有任务执行完成，总耗时: %v\n", elapsed)
}

// Once 单次执行演示
func onceDemo() {
	fmt.Println("\n=== Once 单次执行演示 ===")

	var wg sync.WaitGroup

	// 启动多个 Goroutine，但初始化只会执行一次
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			// 尝试初始化数据
			onceFlag.Do(func() {
				fmt.Printf("Goroutine %d: 执行初始化操作\n", id)
				time.Sleep(500 * time.Millisecond) // 模拟耗时的初始化
				onceData = "初始化完成的数据"
				fmt.Printf("Goroutine %d: 初始化操作完成\n", id)
			})

			// 使用初始化后的数据
			fmt.Printf("Goroutine %d: 使用数据: %s\n", id, onceData)
		}(i + 1)
	}

	wg.Wait()
}

// Atomic 原子操作演示
func atomicDemo() {
	fmt.Println("\n=== Atomic 原子操作演示 ===")

	var wg sync.WaitGroup

	// 重置计数器
	atomic.StoreInt64(&counter, 0)

	// 启动多个 Goroutine 进行原子操作
	numGoroutines := 1000
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			// 原子递增
			atomic.AddInt64(&counter, 1)

			// 原子加载
			current := atomic.LoadInt64(&counter)
			if current%100 == 0 {
				fmt.Printf("当前计数: %d\n", current)
			}
		}()
	}

	wg.Wait()

	finalCount := atomic.LoadInt64(&counter)
	fmt.Printf("最终计数: %d (期望: %d)\n", finalCount, numGoroutines)

	// 原子比较并交换
	fmt.Println("\n原子比较并交换演示:")
	oldValue := finalCount
	newValue := int64(9999)

	if atomic.CompareAndSwapInt64(&counter, oldValue, newValue) {
		fmt.Printf("成功将 %d 替换为 %d\n", oldValue, newValue)
	} else {
		fmt.Printf("替换失败，当前值: %d\n", atomic.LoadInt64(&counter))
	}
}

// Cond 条件变量演示
func condDemo() {
	fmt.Println("\n=== Cond 条件变量演示 ===")

	var (
		mutex sync.Mutex
		cond  = sync.NewCond(&mutex)
		ready bool
		data  []int
		wg    sync.WaitGroup
	)

	// 启动多个等待者
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			mutex.Lock()
			for !ready {
				fmt.Printf("等待者 %d: 等待条件满足\n", id)
				cond.Wait() // 等待条件
			}

			// 条件满足，处理数据
			fmt.Printf("等待者 %d: 条件满足，处理数据: %v\n", id, data)
			mutex.Unlock()
		}(i + 1)
	}

	// 准备数据并通知等待者
	go func() {
		time.Sleep(1 * time.Second)

		mutex.Lock()
		data = []int{1, 2, 3, 4, 5}
		ready = true
		fmt.Println("数据准备完成，通知所有等待者")
		cond.Broadcast() // 通知所有等待者
		mutex.Unlock()
	}()

	wg.Wait()
}

// 银行账户示例：演示多种同步原语的使用
type BankAccount struct {
	balance int64
	mutex   sync.RWMutex
}

func (ba *BankAccount) Deposit(amount int64) {
	ba.mutex.Lock()
	defer ba.mutex.Unlock()

	ba.balance += amount
	fmt.Printf("存款 %d，余额: %d\n", amount, ba.balance)
}

func (ba *BankAccount) Withdraw(amount int64) bool {
	ba.mutex.Lock()
	defer ba.mutex.Unlock()

	if ba.balance >= amount {
		ba.balance -= amount
		fmt.Printf("取款 %d，余额: %d\n", amount, ba.balance)
		return true
	}

	fmt.Printf("取款 %d 失败，余额不足: %d\n", amount, ba.balance)
	return false
}

func (ba *BankAccount) GetBalance() int64 {
	ba.mutex.RLock()
	defer ba.mutex.RUnlock()

	return ba.balance
}

func bankAccountDemo() {
	fmt.Println("\n=== 银行账户示例 ===")

	account := &BankAccount{balance: 1000}
	var wg sync.WaitGroup

	// 多个存款操作
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			amount := int64(rand.Intn(200) + 100)
			account.Deposit(amount)
		}(i)
	}

	// 多个取款操作
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			amount := int64(rand.Intn(300) + 100)
			account.Withdraw(amount)
		}(i)
	}

	// 多个查询余额操作
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			balance := account.GetBalance()
			fmt.Printf("查询 %d: 当前余额 %d\n", id, balance)
		}(i)
	}

	wg.Wait()

	fmt.Printf("最终余额: %d\n", account.GetBalance())
}

// 性能比较：Mutex vs Atomic
func performanceComparison() {
	fmt.Println("\n=== 性能比较：Mutex vs Atomic ===")

	const iterations = 1000000

	// Mutex 版本
	var (
		mutexCounter int64
		mutex        sync.Mutex
	)

	start := time.Now()
	var wg sync.WaitGroup

	for i := 0; i < iterations; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mutex.Lock()
			mutexCounter++
			mutex.Unlock()
		}()
	}
	wg.Wait()
	mutexTime := time.Since(start)

	// Atomic 版本
	var atomicCounter int64

	start = time.Now()
	for i := 0; i < iterations; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			atomic.AddInt64(&atomicCounter, 1)
		}()
	}
	wg.Wait()
	atomicTime := time.Since(start)

	fmt.Printf("Mutex 版本: %d 次操作，耗时: %v\n", mutexCounter, mutexTime)
	fmt.Printf("Atomic 版本: %d 次操作，耗时: %v\n", atomicCounter, atomicTime)
	fmt.Printf("Atomic 比 Mutex 快 %.2f 倍\n", float64(mutexTime)/float64(atomicTime))
}

func main() {
	fmt.Println("=== 同步原语学习 ===")

	// 设置随机种子
	rand.Seed(time.Now().UnixNano())

	// 1. Mutex 互斥锁
	mutexDemo()

	// 2. RWMutex 读写锁
	rwMutexDemo()

	// 3. WaitGroup 等待组
	waitGroupDemo()

	// 4. Once 单次执行
	onceDemo()

	// 5. Atomic 原子操作
	atomicDemo()

	// 6. Cond 条件变量
	condDemo()

	// 7. 银行账户示例
	bankAccountDemo()

	// 8. 性能比较
	performanceComparison()

	fmt.Println("\n=== 同步原语学习完成 ===")
}
