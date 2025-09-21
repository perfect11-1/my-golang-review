package main

import "fmt"

// 数据类型学习
func main() {
	// 1. 基本数据类型

	// 整数类型
	var num1 int = 42
	var num2 int8 = 127
	var num3 uint = 100
	fmt.Printf("int: %d, int8: %d, uint: %d\n", num1, num2, num3)

	// 浮点类型
	var price float32 = 19.99
	var pi float64 = 3.14159265359
	fmt.Printf("float32: %.2f, float64: %.10f\n", price, pi)

	// 布尔类型
	var isActive bool = true
	var isComplete bool = false
	fmt.Printf("活跃状态: %t, 完成状态: %t\n", isActive, isComplete)

	// 字符串类型
	var message string = "Hello, Golang!"
	var multiLine string = `这是一个
多行字符串
可以包含换行`
	fmt.Println("消息:", message)
	fmt.Println("多行字符串:")
	fmt.Println(multiLine)

	// 2. 类型转换
	var a int = 42
	var b float64 = float64(a)
	var c string = fmt.Sprintf("%d", a)
	fmt.Printf("int: %d, float64: %.1f, string: %s\n", a, b, c)

	// 3. 字符串操作
	firstName := "张"
	lastName := "三"
	fullName := firstName + lastName
	fmt.Println("全名:", fullName)

	// 字符串长度
	fmt.Printf("字符串长度: %d\n", len(fullName))

	// 练习：
	// 1. 尝试不同的数据类型
	// 2. 练习类型转换
	// 3. 探索字符串操作方法
}
