package main

import "fmt"

// 数组和切片学习
func main() {
	// 1. 数组 (Array)
	fmt.Println("=== 数组学习 ===")

	// 数组声明和初始化
	var numbers [5]int // 声明一个长度为5的int数组，零值为0
	fmt.Printf("空数组: %v\n", numbers)

	// 数组初始化
	var fruits = [3]string{"苹果", "香蕉", "橙子"}
	fmt.Printf("水果数组: %v\n", fruits)

	// 让编译器计算数组长度
	colors := [...]string{"红色", "绿色", "蓝色", "黄色"}
	fmt.Printf("颜色数组: %v, 长度: %d\n", colors, len(colors))

	// 指定索引初始化
	grades := [5]int{0: 90, 2: 85, 4: 92}
	fmt.Printf("成绩数组: %v\n", grades)

	// 数组操作
	numbers[0] = 10
	numbers[1] = 20
	fmt.Printf("修改后的数组: %v\n", numbers)
	fmt.Printf("第一个元素: %d\n", numbers[0])

	// 遍历数组
	fmt.Println("遍历数组:")
	for i, value := range fruits {
		fmt.Printf("索引 %d: %s\n", i, value)
	}

	// 2. 切片 (Slice)
	fmt.Println("\n=== 切片学习 ===")

	// 切片声明和初始化
	var slice1 []int // 声明一个int切片，零值为nil
	fmt.Printf("空切片: %v, 长度: %d, 容量: %d, 是否为nil: %t\n",
		slice1, len(slice1), cap(slice1), slice1 == nil)

	// 使用make创建切片
	slice2 := make([]int, 3, 5) // 长度3，容量5
	fmt.Printf("make切片: %v, 长度: %d, 容量: %d\n",
		slice2, len(slice2), cap(slice2))

	// 切片字面量
	slice3 := []string{"Go", "Python", "Java", "JavaScript"}
	fmt.Printf("语言切片: %v\n", slice3)

	// 从数组创建切片
	arrayExample := [6]int{1, 2, 3, 4, 5, 6}
	slice4 := arrayExample[1:4] // 从索引1到3（不包括4）
	fmt.Printf("从数组创建切片: %v\n", slice4)

	// 切片操作
	fmt.Println("\n切片操作:")

	// append 添加元素
	slice3 = append(slice3, "C++", "Rust")
	fmt.Printf("添加元素后: %v\n", slice3)

	// 添加另一个切片
	moreLanguages := []string{"Swift", "Kotlin"}
	slice3 = append(slice3, moreLanguages...)
	fmt.Printf("添加切片后: %v\n", slice3)

	// 切片切割
	subSlice := slice3[2:5]
	fmt.Printf("子切片 [2:5]: %v\n", subSlice)

	// copy 复制切片
	copySlice := make([]string, len(slice3))
	copy(copySlice, slice3)
	fmt.Printf("复制的切片: %v\n", copySlice)

	// 删除元素（通过切片重组）
	indexToRemove := 2
	slice3 = append(slice3[:indexToRemove], slice3[indexToRemove+1:]...)
	fmt.Printf("删除索引%d后: %v\n", indexToRemove, slice3)

	// 3. 切片的底层原理演示
	fmt.Println("\n=== 切片底层原理 ===")

	original := []int{1, 2, 3, 4, 5}
	fmt.Printf("原始切片: %v\n", original)

	// 创建共享底层数组的切片
	slice5 := original[1:4]
	slice6 := original[2:5]

	fmt.Printf("slice5 [1:4]: %v\n", slice5)
	fmt.Printf("slice6 [2:5]: %v\n", slice6)

	// 修改slice5会影响原始切片和slice6
	slice5[1] = 100
	fmt.Printf("修改slice5[1]后:\n")
	fmt.Printf("原始切片: %v\n", original)
	fmt.Printf("slice5: %v\n", slice5)
	fmt.Printf("slice6: %v\n", slice6)

	// 4. 实用函数
	fmt.Println("\n=== 实用函数 ===")

	// 查找元素
	languages := []string{"Go", "Python", "Java", "C++"}
	target := "Python"
	index := findString(languages, target)
	if index != -1 {
		fmt.Printf("找到 '%s' 在索引 %d\n", target, index)
	}

	// 过滤切片
	numbers2 := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	evenNumbers := filterEven(numbers2)
	fmt.Printf("偶数: %v\n", evenNumbers)

	// 映射操作
	doubled := mapDouble(numbers2)
	fmt.Printf("翻倍: %v\n", doubled)
}

// 查找字符串在切片中的索引
func findString(slice []string, target string) int {
	for i, value := range slice {
		if value == target {
			return i
		}
	}
	return -1
}

// 过滤偶数
func filterEven(numbers []int) []int {
	var result []int
	for _, num := range numbers {
		if num%2 == 0 {
			result = append(result, num)
		}
	}
	return result
}

// 映射操作：每个元素乘以2
func mapDouble(numbers []int) []int {
	result := make([]int, len(numbers))
	for i, num := range numbers {
		result[i] = num * 2
	}
	return result
}
