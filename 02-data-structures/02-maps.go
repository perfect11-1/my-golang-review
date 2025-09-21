package main

import "fmt"

// 映射 (Map) 学习
func main() {
	// 1. 映射的创建和初始化
	fmt.Println("=== 映射基础 ===")

	// 声明一个空映射
	var scores map[string]int
	fmt.Printf("空映射: %v, 是否为nil: %t\n", scores, scores == nil)

	// 使用make创建映射
	scores = make(map[string]int)
	fmt.Printf("make映射: %v\n", scores)

	// 映射字面量
	studentGrades := map[string]int{
		"Alice":   95,
		"Bob":     87,
		"Charlie": 92,
		"Diana":   88,
	}
	fmt.Printf("学生成绩: %v\n", studentGrades)

	// 2. 映射的基本操作
	fmt.Println("\n=== 映射操作 ===")

	// 添加/修改元素
	scores["Alice"] = 95
	scores["Bob"] = 87
	scores["Charlie"] = 92
	fmt.Printf("添加元素后: %v\n", scores)

	// 获取元素
	aliceScore := scores["Alice"]
	fmt.Printf("Alice的分数: %d\n", aliceScore)

	// 检查键是否存在
	score, exists := scores["David"]
	if exists {
		fmt.Printf("David的分数: %d\n", score)
	} else {
		fmt.Printf("David不在映射中，默认值: %d\n", score)
	}

	// 删除元素
	delete(scores, "Bob")
	fmt.Printf("删除Bob后: %v\n", scores)

	// 获取映射长度
	fmt.Printf("映射长度: %d\n", len(scores))

	// 3. 遍历映射
	fmt.Println("\n=== 遍历映射 ===")

	fmt.Println("遍历键值对:")
	for name, score := range studentGrades {
		fmt.Printf("%s: %d分\n", name, score)
	}

	fmt.Println("只遍历键:")
	for name := range studentGrades {
		fmt.Printf("学生: %s\n", name)
	}

	fmt.Println("只遍历值:")
	for _, score := range studentGrades {
		fmt.Printf("分数: %d\n", score)
	}

	// 4. 复杂映射类型
	fmt.Println("\n=== 复杂映射类型 ===")

	// 映射的值为切片
	classGrades := map[string][]int{
		"数学": {95, 87, 92, 88, 90},
		"英语": {88, 92, 85, 90, 87},
		"物理": {90, 85, 88, 92, 89},
	}

	fmt.Println("各科成绩:")
	for subject, grades := range classGrades {
		avg := calculateAverage(grades)
		fmt.Printf("%s: %v, 平均分: %.1f\n", subject, grades, avg)
	}

	// 嵌套映射
	studentInfo := map[string]map[string]interface{}{
		"Alice": {
			"age":    20,
			"major":  "计算机科学",
			"gpa":    3.8,
			"active": true,
		},
		"Bob": {
			"age":    21,
			"major":  "数学",
			"gpa":    3.6,
			"active": false,
		},
	}

	fmt.Println("\n学生信息:")
	for name, info := range studentInfo {
		fmt.Printf("%s: %v\n", name, info)
	}

	// 5. 映射作为集合使用
	fmt.Println("\n=== 映射作为集合 ===")

	// 使用映射实现集合
	uniqueWords := make(map[string]bool)
	words := []string{"apple", "banana", "apple", "cherry", "banana", "date"}

	// 添加到集合
	for _, word := range words {
		uniqueWords[word] = true
	}

	fmt.Printf("原始单词: %v\n", words)
	fmt.Print("唯一单词: ")
	for word := range uniqueWords {
		fmt.Printf("%s ", word)
	}
	fmt.Println()

	// 6. 实用函数
	fmt.Println("\n=== 实用函数 ===")

	// 反转映射
	originalMap := map[string]int{"a": 1, "b": 2, "c": 3}
	reversedMap := reverseMap(originalMap)
	fmt.Printf("原映射: %v\n", originalMap)
	fmt.Printf("反转映射: %v\n", reversedMap)

	// 合并映射
	map1 := map[string]int{"a": 1, "b": 2}
	map2 := map[string]int{"c": 3, "d": 4}
	merged := mergeMaps(map1, map2)
	fmt.Printf("合并映射: %v\n", merged)

	// 过滤映射
	allScores := map[string]int{"Alice": 95, "Bob": 65, "Charlie": 92, "Diana": 58}
	passingScores := filterMap(allScores, func(score int) bool {
		return score >= 70
	})
	fmt.Printf("及格分数: %v\n", passingScores)
}

// 计算平均分
func calculateAverage(numbers []int) float64 {
	if len(numbers) == 0 {
		return 0
	}
	sum := 0
	for _, num := range numbers {
		sum += num
	}
	return float64(sum) / float64(len(numbers))
}

// 反转映射（键值互换）
func reverseMap(original map[string]int) map[int]string {
	reversed := make(map[int]string)
	for key, value := range original {
		reversed[value] = key
	}
	return reversed
}

// 合并两个映射
func mergeMaps(map1, map2 map[string]int) map[string]int {
	result := make(map[string]int)

	// 复制第一个映射
	for key, value := range map1 {
		result[key] = value
	}

	// 复制第二个映射
	for key, value := range map2 {
		result[key] = value
	}

	return result
}

// 过滤映射
func filterMap(original map[string]int, predicate func(int) bool) map[string]int {
	result := make(map[string]int)
	for key, value := range original {
		if predicate(value) {
			result[key] = value
		}
	}
	return result
}
