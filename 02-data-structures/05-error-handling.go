package main

import (
	"errors"
	"fmt"
	"strconv"
)

// 错误处理学习

// 1. 基本错误处理
func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("除数不能为零")
	}
	return a / b, nil
}

// 2. 自定义错误类型
type MathError struct {
	Op     string
	Values []float64
	Err    string
}

func (e *MathError) Error() string {
	return fmt.Sprintf("数学运算错误 [%s]: %s, 操作数: %v", e.Op, e.Err, e.Values)
}

func safeDivide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, &MathError{
			Op:     "除法",
			Values: []float64{a, b},
			Err:    "除数不能为零",
		}
	}
	return a / b, nil
}

// 3. 错误包装
func parseAndDivide(aStr, bStr string) (float64, error) {
	a, err := strconv.ParseFloat(aStr, 64)
	if err != nil {
		return 0, fmt.Errorf("解析第一个数字失败: %w", err)
	}
	
	b, err := strconv.ParseFloat(bStr, 64)
	if err != nil {
		return 0, fmt.Errorf("解析第二个数字失败: %w", err)
	}
	
	result, err := safeDivide(a, b)
	if err != nil {
		return 0, fmt.Errorf("计算失败: %w", err)
	}
	
	return result, nil
}

// 4. 多个错误的处理
type ValidationErrors []error

func (ve ValidationErrors) Error() string {
	if len(ve) == 0 {
		return "没有错误"
	}
	
	result := "验证错误:\n"
	for i, err := range ve {
		result += fmt.Sprintf("  %d. %s\n", i+1, err.Error())
	}
	return result
}

type User struct {
	Name  string
	Email string
	Age   int
}

func validateUser(user User) error {
	var errs ValidationErrors
	
	if user.Name == "" {
		errs = append(errs, errors.New("姓名不能为空"))
	}
	
	if user.Email == "" {
		errs = append(errs, errors.New("邮箱不能为空"))
	} else if !isValidEmail(user.Email) {
		errs = append(errs, errors.New("邮箱格式不正确"))
	}
	
	if user.Age < 0 {
		errs = append(errs, errors.New("年龄不能为负数"))
	} else if user.Age > 150 {
		errs = append(errs, errors.New("年龄不能超过150岁"))
	}
	
	if len(errs) > 0 {
		return errs
	}
	
	return nil
}

func isValidEmail(email string) bool {
	// 简单的邮箱验证
	return len(email) > 5 && 
		   fmt.Sprintf("%s", email)[0] != '@' && 
		   fmt.Sprintf("%s", email)[len(email)-1] != '@'
}

// 5. 错误处理的最佳实践
func processFile(filename string) error {
	// 模拟文件处理
	if filename == "" {
		return errors.New("文件名不能为空")
	}
	
	if filename == "nonexistent.txt" {
		return fmt.Errorf("文件不存在: %s", filename)
	}
	
	if filename == "permission.txt" {
		return fmt.Errorf("没有权限访问文件: %s", filename)
	}
	
	fmt.Printf("成功处理文件: %s\n", filename)
	return nil
}

// 6. panic 和 recover 示例
func riskyOperation(value int) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("捕获到 panic: %v\n", r)
		}
	}()
	
	if value < 0 {
		panic("值不能为负数")
	}
	
	if value == 0 {
		panic("值不能为零")
	}
	
	fmt.Printf("安全操作，值为: %d\n", value)
}

// 7. 错误处理工具函数
func must(value interface{}, err error) interface{} {
	if err != nil {
		panic(err)
	}
	return value
}

func ignore(_ interface{}, _ error) {
	// 忽略错误（谨慎使用）
}

func main() {
	// 1. 基本错误处理
	fmt.Println("=== 基本错误处理 ===")
	
	result, err := divide(10, 2)
	if err != nil {
		fmt.Printf("错误: %v\n", err)
	} else {
		fmt.Printf("10 / 2 = %.2f\n", result)
	}
	
	result, err = divide(10, 0)
	if err != nil {
		fmt.Printf("错误: %v\n", err)
	} else {
		fmt.Printf("10 / 0 = %.2f\n", result)
	}
	
	// 2. 自定义错误类型
	fmt.Println("\n=== 自定义错误类型 ===")
	
	result, err = safeDivide(15, 3)
	if err != nil {
		fmt.Printf("错误: %v\n", err)
	} else {
		fmt.Printf("15 / 3 = %.2f\n", result)
	}
	
	result, err = safeDivide(10, 0)
	if err != nil {
		fmt.Printf("错误: %v\n", err)
		
		// 类型断言检查具体错误类型
		if mathErr, ok := err.(*MathError); ok {
			fmt.Printf("错误类型: %s, 操作数: %v\n", mathErr.Op, mathErr.Values)
		}
	}
	
	// 3. 错误包装
	fmt.Println("\n=== 错误包装 ===")
	
	result, err = parseAndDivide("20", "4")
	if err != nil {
		fmt.Printf("错误: %v\n", err)
	} else {
		fmt.Printf("20 / 4 = %.2f\n", result)
	}
	
	result, err = parseAndDivide("abc", "4")
	if err != nil {
		fmt.Printf("错误: %v\n", err)
	}
	
	result, err = parseAndDivide("20", "0")
	if err != nil {
		fmt.Printf("错误: %v\n", err)
	}
	
	// 4. 多个错误处理
	fmt.Println("\n=== 多个错误处理 ===")
	
	validUser := User{Name: "张三", Email: "zhangsan@example.com", Age: 25}
	if err := validateUser(validUser); err != nil {
		fmt.Printf("验证失败: %v\n", err)
	} else {
		fmt.Printf("用户验证通过: %+v\n", validUser)
	}
	
	invalidUser := User{Name: "", Email: "invalid-email", Age: -5}
	if err := validateUser(invalidUser); err != nil {
		fmt.Printf("验证失败:\n%v", err)
	}
	
	// 5. 文件处理错误示例
	fmt.Println("\n=== 文件处理错误 ===")
	
	files := []string{"document.txt", "", "nonexistent.txt", "permission.txt"}
	
	for _, filename := range files {
		if err := processFile(filename); err != nil {
			fmt.Printf("处理文件 '%s' 失败: %v\n", filename, err)
		}
	}
	
	// 6. panic 和 recover
	fmt.Println("\n=== panic 和 recover ===")
	
	values := []int{10, 5, 0, -3, 8}
	
	for _, value := range values {
		riskyOperation(value)
	}
	
	// 7. 错误处理工具函数使用
	fmt.Println("\n=== 错误处理工具函数 ===")
	
	// must 函数示例（会在错误时 panic）
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("must 函数捕获到错误: %v\n", r)
		}
	}()
	
	// 正常情况
	safeResult := must(divide(20, 4)).(float64)
	fmt.Printf("使用 must: 20 / 4 = %.2f\n", safeResult)
	
	// 这会导致 panic
	// unsafeResult := must(divide(20, 0)).(float64)
	
	// ignore 函数示例
	ignore(divide(30, 6)) // 忽略结果和错误
	fmt.Println("使用 ignore 函数忽略了结果")
	
	// 8. 错误处理的最佳实践总结
	fmt.Println("\n=== 错误处理最佳实践 ===")
	fmt.Println("1. 总是检查错误")
	fmt.Println("2. 提供有意义的错误信息")
	fmt.Println("3. 使用错误包装传递上下文")
	fmt.Println("4. 自定义错误类型提供更多信息")
	fmt.Println("5. 谨慎使用 panic，主要用于不可恢复的错误")
	fmt.Println("6. 使用 defer 和 recover 进行错误恢复")
}