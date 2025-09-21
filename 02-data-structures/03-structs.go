package main

import (
	"fmt"
	"time"
)

// 结构体学习

// 1. 基本结构体定义
type Person struct {
	Name     string
	Age      int
	Email    string
	IsActive bool
}

// 2. 嵌入字段的结构体
type Address struct {
	Street   string
	City     string
	Province string
	ZipCode  string
}

type Employee struct {
	Person     // 嵌入Person结构体
	Address    // 嵌入Address结构体
	ID         int
	Salary     float64
	Department string
	HireDate   time.Time
}

// 3. 结构体方法
// 值接收者方法
func (p Person) GetFullInfo() string {
	return fmt.Sprintf("姓名: %s, 年龄: %d, 邮箱: %s", p.Name, p.Age, p.Email)
}

// 指针接收者方法（可以修改结构体）
func (p *Person) UpdateEmail(newEmail string) {
	p.Email = newEmail
}

func (p *Person) Birthday() {
	p.Age++
}

// Employee的方法
func (e Employee) GetSalaryInfo() string {
	return fmt.Sprintf("%s 的薪资: ¥%.2f", e.Name, e.Salary)
}

func (e *Employee) GiveRaise(amount float64) {
	e.Salary += amount
}

func (e Employee) WorkYears() int {
	return int(time.Since(e.HireDate).Hours() / 24 / 365)
}

// 4. 构造函数
func NewPerson(name string, age int, email string) *Person {
	return &Person{
		Name:     name,
		Age:      age,
		Email:    email,
		IsActive: true,
	}
}

func NewEmployee(name string, age int, email string, id int, salary float64, department string) *Employee {
	return &Employee{
		Person: Person{
			Name:     name,
			Age:      age,
			Email:    email,
			IsActive: true,
		},
		Address: Address{
			City:     "未设置",
			Province: "未设置",
		},
		ID:         id,
		Salary:     salary,
		Department: department,
		HireDate:   time.Now(),
	}
}

func main() {
	// 1. 结构体的创建和初始化
	fmt.Println("=== 结构体基础 ===")

	// 零值结构体
	var p1 Person
	fmt.Printf("零值结构体: %+v\n", p1)

	// 字面量初始化
	p2 := Person{
		Name:     "张三",
		Age:      25,
		Email:    "zhangsan@example.com",
		IsActive: true,
	}
	fmt.Printf("字面量初始化: %+v\n", p2)

	// 部分字段初始化
	p3 := Person{
		Name: "李四",
		Age:  30,
	}
	fmt.Printf("部分初始化: %+v\n", p3)

	// 使用构造函数
	p4 := NewPerson("王五", 28, "wangwu@example.com")
	fmt.Printf("构造函数创建: %+v\n", *p4)

	// 2. 结构体字段访问
	fmt.Println("\n=== 字段访问 ===")

	fmt.Printf("姓名: %s\n", p2.Name)
	fmt.Printf("年龄: %d\n", p2.Age)

	// 修改字段
	p2.Age = 26
	fmt.Printf("修改年龄后: %+v\n", p2)

	// 指针访问
	fmt.Printf("指针访问姓名: %s\n", p4.Name)
	p4.Age = 29
	fmt.Printf("修改指针结构体: %+v\n", *p4)

	// 3. 结构体方法调用
	fmt.Println("\n=== 方法调用 ===")

	// 值接收者方法
	info := p2.GetFullInfo()
	fmt.Println(info)

	// 指针接收者方法
	fmt.Printf("修改邮箱前: %s\n", p2.Email)
	p2.UpdateEmail("zhangsan_new@example.com")
	fmt.Printf("修改邮箱后: %s\n", p2.Email)

	// 生日方法
	fmt.Printf("生日前年龄: %d\n", p4.Age)
	p4.Birthday()
	fmt.Printf("生日后年龄: %d\n", p4.Age)

	// 4. 嵌入结构体
	fmt.Println("\n=== 嵌入结构体 ===")

	emp := NewEmployee("赵六", 32, "zhaoliu@company.com", 1001, 8000.0, "技术部")
	fmt.Printf("员工信息: %+v\n", *emp)

	// 访问嵌入字段
	fmt.Printf("员工姓名: %s\n", emp.Name) // 直接访问Person的字段
	fmt.Printf("员工年龄: %d\n", emp.Age)  // 直接访问Person的字段
	fmt.Printf("员工ID: %d\n", emp.ID)   // Employee自己的字段
	fmt.Printf("员工城市: %s\n", emp.City) // 直接访问Address的字段

	// 设置地址信息
	emp.Street = "中关村大街1号"
	emp.City = "北京"
	emp.Province = "北京市"
	emp.ZipCode = "100000"

	// 调用嵌入结构体的方法
	fmt.Println(emp.GetFullInfo())   // Person的方法
	fmt.Println(emp.GetSalaryInfo()) // Employee的方法

	// 给员工加薪
	fmt.Printf("加薪前: %s\n", emp.GetSalaryInfo())
	emp.GiveRaise(1000.0)
	fmt.Printf("加薪后: %s\n", emp.GetSalaryInfo())

	// 5. 结构体比较
	fmt.Println("\n=== 结构体比较 ===")

	person1 := Person{Name: "Alice", Age: 25, Email: "alice@example.com", IsActive: true}
	person2 := Person{Name: "Alice", Age: 25, Email: "alice@example.com", IsActive: true}
	person3 := Person{Name: "Bob", Age: 30, Email: "bob@example.com", IsActive: true}

	fmt.Printf("person1 == person2: %t\n", person1 == person2)
	fmt.Printf("person1 == person3: %t\n", person1 == person3)

	// 6. 匿名结构体
	fmt.Println("\n=== 匿名结构体 ===")

	config := struct {
		Host     string
		Port     int
		Username string
		Password string
	}{
		Host:     "localhost",
		Port:     3306,
		Username: "admin",
		Password: "secret",
	}

	fmt.Printf("配置信息: %+v\n", config)

	// 7. 结构体切片
	fmt.Println("\n=== 结构体切片 ===")

	people := []Person{
		{Name: "Alice", Age: 25, Email: "alice@example.com", IsActive: true},
		{Name: "Bob", Age: 30, Email: "bob@example.com", IsActive: true},
		{Name: "Charlie", Age: 35, Email: "charlie@example.com", IsActive: false},
	}

	fmt.Println("所有人员:")
	for i, person := range people {
		fmt.Printf("%d. %s\n", i+1, person.GetFullInfo())
	}

	// 过滤活跃用户
	activePeople := filterActivePeople(people)
	fmt.Printf("活跃用户数量: %d\n", len(activePeople))

	// 8. 结构体作为映射值
	fmt.Println("\n=== 结构体映射 ===")

	userMap := make(map[int]Person)
	userMap[1] = Person{Name: "用户1", Age: 25, Email: "user1@example.com", IsActive: true}
	userMap[2] = Person{Name: "用户2", Age: 30, Email: "user2@example.com", IsActive: true}

	for id, user := range userMap {
		fmt.Printf("ID %d: %s\n", id, user.GetFullInfo())
	}
}

// 过滤活跃用户
func filterActivePeople(people []Person) []Person {
	var active []Person
	for _, person := range people {
		if person.IsActive {
			active = append(active, person)
		}
	}
	return active
}
