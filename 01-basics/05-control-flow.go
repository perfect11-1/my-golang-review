package main

import (
	"fmt"
	"math/rand"
	"time"
)

// 控制流学习
func main() {
	// 1. if/else 语句
	age := 20
	if age >= 18 {
		fmt.Println("你已经成年了")
	} else {
		fmt.Println("你还未成年")
	}

	// if 语句的初始化
	if score := 85; score >= 90 {
		fmt.Println("优秀")
	} else if score >= 80 {
		fmt.Println("良好")
	} else if score >= 60 {
		fmt.Println("及格")
	} else {
		fmt.Println("不及格")
	}

	// 2. switch 语句
	day := time.Now().Weekday()
	switch day {
	case time.Monday:
		fmt.Println("今天是星期一")
	case time.Tuesday:
		fmt.Println("今天是星期二")
	case time.Wednesday:
		fmt.Println("今天是星期三")
	case time.Thursday:
		fmt.Println("今天是星期四")
	case time.Friday:
		fmt.Println("今天是星期五")
	case time.Saturday, time.Sunday:
		fmt.Println("今天是周末")
	}

	// switch 无表达式
	temperature := 25
	switch {
	case temperature < 0:
		fmt.Println("结冰了")
	case temperature < 10:
		fmt.Println("很冷")
	case temperature < 20:
		fmt.Println("凉爽")
	case temperature < 30:
		fmt.Println("温暖")
	default:
		fmt.Println("炎热")
	}

	// 3. for 循环

	// 基本 for 循环
	fmt.Println("基本 for 循环:")
	for i := 1; i <= 5; i++ {
		fmt.Printf("%d ", i)
	}
	fmt.Println()

	// while 风格的 for 循环
	fmt.Println("while 风格循环:")
	count := 0
	for count < 3 {
		fmt.Printf("计数: %d\n", count)
		count++
	}

	// 无限循环（需要 break 退出）
	fmt.Println("无限循环示例:")
	counter := 0
	for {
		if counter >= 3 {
			break
		}
		fmt.Printf("无限循环计数: %d\n", counter)
		counter++
	}

	// 4. range 遍历

	// 遍历数组/切片
	numbers := []int{10, 20, 30, 40, 50}
	fmt.Println("遍历切片:")
	for index, value := range numbers {
		fmt.Printf("索引: %d, 值: %d\n", index, value)
	}

	// 只要值，忽略索引
	fmt.Println("只获取值:")
	for _, value := range numbers {
		fmt.Printf("%d ", value)
	}
	fmt.Println()

	// 遍历字符串
	message := "Hello"
	fmt.Println("遍历字符串:")
	for i, char := range message {
		fmt.Printf("位置 %d: %c\n", i, char)
	}

	// 遍历 map
	scores := map[string]int{
		"Alice": 95,
		"Bob":   87,
		"Carol": 92,
	}
	fmt.Println("遍历 map:")
	for name, score := range scores {
		fmt.Printf("%s: %d 分\n", name, score)
	}

	// 5. 控制语句：break 和 continue
	fmt.Println("break 和 continue 示例:")
	for i := 1; i <= 10; i++ {
		if i%2 == 0 {
			continue // 跳过偶数
		}
		if i > 7 {
			break // 大于 7 时退出
		}
		fmt.Printf("%d ", i)
	}
	fmt.Println()

	// 练习项目：猜数字游戏
	playGuessingGame()
}

// 猜数字游戏
func playGuessingGame() {
	fmt.Println("\n=== 猜数字游戏 ===")
	rand.Seed(time.Now().UnixNano())
	target := rand.Intn(100) + 1
	attempts := 0
	maxAttempts := 7

	fmt.Printf("我想了一个 1-100 之间的数字，你有 %d 次机会猜中它！\n", maxAttempts)

	for attempts < maxAttempts {
		attempts++
		var guess int
		fmt.Printf("第 %d 次猜测，请输入你的数字: ", attempts)

		// 这里简化处理，实际项目中会处理用户输入
		// 为了演示，我们随机生成一个猜测
		guess = rand.Intn(100) + 1
		fmt.Printf("%d\n", guess)

		if guess == target {
			fmt.Printf("🎉 恭喜！你在第 %d 次猜中了数字 %d！\n", attempts, target)
			return
		} else if guess < target {
			fmt.Println("太小了，再试试更大的数字")
		} else {
			fmt.Println("太大了，再试试更小的数字")
		}
	}

	fmt.Printf("😢 很遗憾，你没有在 %d 次内猜中。正确答案是 %d\n", maxAttempts, target)
}
