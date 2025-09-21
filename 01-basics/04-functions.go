package main

import "fmt"

// 函数学习

// 1. 基本函数定义
func greet(name string) {
	fmt.Printf("你好, %s!\n", name)
}

// 2. 带返回值的函数
func add(a, b int) int {
	return a + b
}

// 3. 多返回值函数
func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("除数不能为零")
	}
	return a / b, nil
}

// 4. 命名返回值
func calculate(a, b int) (sum, product int) {
	sum = a + b
	product = a * b
	return // 自动返回命名的返回值
}

// 5. 可变参数函数
func sum(numbers ...int) int {
	total := 0
	for _, num := range numbers {
		total += num
	}
	return total
}

func main() {
	// 调用基本函数
	greet("小明")

	// 调用带返回值的函数
	result := add(10, 20)
	fmt.Printf("10 + 20 = %d\n", result)

	// 调用多返回值函数
	quotient, err := divide(10, 3)
	if err != nil {
		fmt.Println("错误:", err)
	} else {
		fmt.Printf("10 / 3 = %.2f\n", quotient)
	}

	// 调用命名返回值函数
	s, p := calculate(4, 5)
	fmt.Printf("4 + 5 = %d, 4 * 5 = %d\n", s, p)

	// 调用可变参数函数
	total := sum(1, 2, 3, 4, 5)
	fmt.Printf("1+2+3+4+5 = %d\n", total)

	// 6. 匿名函数
	square := func(x int) int {
		return x * x
	}
	fmt.Printf("5 的平方 = %d\n", square(5))

	// 7. 函数作为参数
	numbers := []int{1, 2, 3, 4, 5}
	processNumbers(numbers, func(x int) int {
		return x * 2
	})

	// 练习：
	// 1. 编写一个计算圆面积的函数
	// 2. 编写一个判断奇偶数的函数
	// 3. 尝试使用匿名函数
}

// 高阶函数示例
func processNumbers(numbers []int, processor func(int) int) {
	fmt.Print("处理后的数字: ")
	for _, num := range numbers {
		fmt.Printf("%d ", processor(num))
	}
	fmt.Println()
}
