package main

import "fmt"

// 第一个 Go 程序
// 学习要点：
// 1. package main 声明
// 2. import 导入包
// 3. main 函数作为程序入口
func main() {
	// 基本输出
	fmt.Println("Hello, World!")
	fmt.Println("欢迎学习 Golang!")

	// 格式化输出
	name := "Gopher"
	age := 25
	fmt.Printf("我是 %s，今年 %d 岁\n", name, age)

	// 练习：修改上面的代码，输出你自己的信息
}

// 运行方式：
// go run 01-hello-world.go
