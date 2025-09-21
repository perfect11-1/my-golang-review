package main

import "fmt"

// 变量和常量学习
func main() {
	// 1. 变量声明的几种方式

	// 方式一：var 关键字声明
	var name string
	name = "Alice"
	fmt.Println("姓名:", name)

	// 方式二：声明并初始化
	var age int = 25
	fmt.Println("年龄:", age)

	// 方式三：类型推断
	var city = "北京"
	fmt.Println("城市:", city)

	// 方式四：短变量声明（最常用）
	email := "alice@example.com"
	fmt.Println("邮箱:", email)

	// 2. 多变量声明
	var (
		firstName = "张"
		lastName  = "三"
		isStudent = true
	)
	fmt.Printf("全名: %s%s, 是学生: %t\n", firstName, lastName, isStudent)

	// 3. 常量
	const PI = 3.14159
	const greeting = "你好"
	fmt.Printf("圆周率: %.2f\n", PI)
	fmt.Println("问候语:", greeting)

	// 4. 零值概念
	var (
		defaultInt    int
		defaultFloat  float64
		defaultBool   bool
		defaultString string
	)
	fmt.Printf("int 零值: %d\n", defaultInt)
	fmt.Printf("float64 零值: %f\n", defaultFloat)
	fmt.Printf("bool 零值: %t\n", defaultBool)
	fmt.Printf("string 零值: '%s'\n", defaultString)

	// 练习：
	// 1. 声明你的个人信息变量
	// 2. 尝试不同的声明方式
	// 3. 观察不同类型的零值
}
