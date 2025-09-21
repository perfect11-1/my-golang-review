package main

import (
	"fmt"
	"sort"
	"strings"
)

// 学生管理系统 - 综合实践项目

// 学生结构体
type Student struct {
	ID     int
	Name   string
	Age    int
	Email  string
	Grades map[string]float64 // 科目 -> 成绩
}

// 学生管理器
type StudentManager struct {
	students map[int]*Student
	nextID   int
}

// 自定义错误类型
type StudentError struct {
	Operation string
	StudentID int
	Message   string
}

func (e *StudentError) Error() string {
	return fmt.Sprintf("学生管理错误 [%s] ID:%d - %s", e.Operation, e.StudentID, e.Message)
}

// 创建新的学生管理器
func NewStudentManager() *StudentManager {
	return &StudentManager{
		students: make(map[int]*Student),
		nextID:   1,
	}
}

// 添加学生
func (sm *StudentManager) AddStudent(name string, age int, email string) (*Student, error) {
	if name == "" {
		return nil, &StudentError{
			Operation: "添加学生",
			StudentID: 0,
			Message:   "姓名不能为空",
		}
	}

	if age < 0 || age > 100 {
		return nil, &StudentError{
			Operation: "添加学生",
			StudentID: 0,
			Message:   "年龄必须在0-100之间",
		}
	}

	if !isValidEmail(email) {
		return nil, &StudentError{
			Operation: "添加学生",
			StudentID: 0,
			Message:   "邮箱格式不正确",
		}
	}

	student := &Student{
		ID:     sm.nextID,
		Name:   name,
		Age:    age,
		Email:  email,
		Grades: make(map[string]float64),
	}

	sm.students[sm.nextID] = student
	sm.nextID++

	return student, nil
}

// 获取学生
func (sm *StudentManager) GetStudent(id int) (*Student, error) {
	student, exists := sm.students[id]
	if !exists {
		return nil, &StudentError{
			Operation: "获取学生",
			StudentID: id,
			Message:   "学生不存在",
		}
	}
	return student, nil
}

// 更新学生信息
func (sm *StudentManager) UpdateStudent(id int, name string, age int, email string) error {
	student, err := sm.GetStudent(id)
	if err != nil {
		return err
	}

	if name != "" {
		student.Name = name
	}

	if age > 0 {
		if age > 100 {
			return &StudentError{
				Operation: "更新学生",
				StudentID: id,
				Message:   "年龄不能超过100岁",
			}
		}
		student.Age = age
	}

	if email != "" {
		if !isValidEmail(email) {
			return &StudentError{
				Operation: "更新学生",
				StudentID: id,
				Message:   "邮箱格式不正确",
			}
		}
		student.Email = email
	}

	return nil
}

// 删除学生
func (sm *StudentManager) DeleteStudent(id int) error {
	if _, exists := sm.students[id]; !exists {
		return &StudentError{
			Operation: "删除学生",
			StudentID: id,
			Message:   "学生不存在",
		}
	}

	delete(sm.students, id)
	return nil
}

// 添加成绩
func (sm *StudentManager) AddGrade(studentID int, subject string, grade float64) error {
	student, err := sm.GetStudent(studentID)
	if err != nil {
		return err
	}

	if subject == "" {
		return &StudentError{
			Operation: "添加成绩",
			StudentID: studentID,
			Message:   "科目名称不能为空",
		}
	}

	if grade < 0 || grade > 100 {
		return &StudentError{
			Operation: "添加成绩",
			StudentID: studentID,
			Message:   "成绩必须在0-100之间",
		}
	}

	student.Grades[subject] = grade
	return nil
}

// 获取学生平均成绩
func (sm *StudentManager) GetAverageGrade(studentID int) (float64, error) {
	student, err := sm.GetStudent(studentID)
	if err != nil {
		return 0, err
	}

	if len(student.Grades) == 0 {
		return 0, &StudentError{
			Operation: "计算平均成绩",
			StudentID: studentID,
			Message:   "该学生没有成绩记录",
		}
	}

	total := 0.0
	for _, grade := range student.Grades {
		total += grade
	}

	return total / float64(len(student.Grades)), nil
}

// 获取所有学生
func (sm *StudentManager) GetAllStudents() []*Student {
	students := make([]*Student, 0, len(sm.students))
	for _, student := range sm.students {
		students = append(students, student)
	}

	// 按ID排序
	sort.Slice(students, func(i, j int) bool {
		return students[i].ID < students[j].ID
	})

	return students
}

// 按姓名搜索学生
func (sm *StudentManager) SearchByName(name string) []*Student {
	var results []*Student
	name = strings.ToLower(name)

	for _, student := range sm.students {
		if strings.Contains(strings.ToLower(student.Name), name) {
			results = append(results, student)
		}
	}

	return results
}

// 获取成绩排行榜
func (sm *StudentManager) GetRanking() []*Student {
	students := sm.GetAllStudents()

	// 按平均成绩排序
	sort.Slice(students, func(i, j int) bool {
		avgI, _ := sm.GetAverageGrade(students[i].ID)
		avgJ, _ := sm.GetAverageGrade(students[j].ID)
		return avgI > avgJ
	})

	return students
}

// 统计信息
func (sm *StudentManager) GetStatistics() map[string]interface{} {
	stats := make(map[string]interface{})

	totalStudents := len(sm.students)
	stats["总学生数"] = totalStudents

	if totalStudents == 0 {
		return stats
	}

	totalAge := 0
	totalGrades := 0.0
	gradeCount := 0
	subjectGrades := make(map[string][]float64)

	for _, student := range sm.students {
		totalAge += student.Age

		for subject, grade := range student.Grades {
			totalGrades += grade
			gradeCount++
			subjectGrades[subject] = append(subjectGrades[subject], grade)
		}
	}

	stats["平均年龄"] = float64(totalAge) / float64(totalStudents)

	if gradeCount > 0 {
		stats["总体平均成绩"] = totalGrades / float64(gradeCount)
	}

	// 各科目平均成绩
	subjectAvg := make(map[string]float64)
	for subject, grades := range subjectGrades {
		total := 0.0
		for _, grade := range grades {
			total += grade
		}
		subjectAvg[subject] = total / float64(len(grades))
	}
	stats["各科平均成绩"] = subjectAvg

	return stats
}

// 邮箱验证函数
func isValidEmail(email string) bool {
	return len(email) > 5 &&
		strings.Contains(email, "@") &&
		strings.Contains(email, ".") &&
		!strings.HasPrefix(email, "@") &&
		!strings.HasSuffix(email, "@")
}

// 打印学生信息
func printStudent(student *Student) {
	fmt.Printf("ID: %d, 姓名: %s, 年龄: %d, 邮箱: %s\n",
		student.ID, student.Name, student.Age, student.Email)

	if len(student.Grades) > 0 {
		fmt.Print("  成绩: ")
		for subject, grade := range student.Grades {
			fmt.Printf("%s:%.1f ", subject, grade)
		}
		fmt.Println()
	}
}

// 打印统计信息
func printStatistics(stats map[string]interface{}) {
	fmt.Println("=== 统计信息 ===")
	for key, value := range stats {
		switch v := value.(type) {
		case int:
			fmt.Printf("%s: %d\n", key, v)
		case float64:
			fmt.Printf("%s: %.2f\n", key, v)
		case map[string]float64:
			fmt.Printf("%s:\n", key)
			for subject, avg := range v {
				fmt.Printf("  %s: %.2f\n", subject, avg)
			}
		}
	}
}

func main() {
	fmt.Println("=== 学生管理系统演示 ===")

	// 创建学生管理器
	sm := NewStudentManager()

	// 1. 添加学生
	fmt.Println("\n1. 添加学生")
	students := []struct {
		name  string
		age   int
		email string
	}{
		{"张三", 20, "zhangsan@example.com"},
		{"李四", 19, "lisi@example.com"},
		{"王五", 21, "wangwu@example.com"},
		{"赵六", 18, "zhaoliu@example.com"},
	}

	for _, s := range students {
		student, err := sm.AddStudent(s.name, s.age, s.email)
		if err != nil {
			fmt.Printf("添加学生失败: %v\n", err)
		} else {
			fmt.Printf("成功添加学生: %s (ID: %d)\n", student.Name, student.ID)
		}
	}

	// 2. 添加成绩
	fmt.Println("\n2. 添加成绩")
	grades := []struct {
		studentID int
		subject   string
		grade     float64
	}{
		{1, "数学", 95.0},
		{1, "英语", 87.5},
		{1, "物理", 92.0},
		{2, "数学", 88.0},
		{2, "英语", 91.5},
		{2, "化学", 85.0},
		{3, "数学", 78.5},
		{3, "英语", 82.0},
		{4, "数学", 96.5},
		{4, "物理", 89.0},
	}

	for _, g := range grades {
		err := sm.AddGrade(g.studentID, g.subject, g.grade)
		if err != nil {
			fmt.Printf("添加成绩失败: %v\n", err)
		} else {
			fmt.Printf("为学生 %d 添加 %s 成绩: %.1f\n", g.studentID, g.subject, g.grade)
		}
	}

	// 3. 显示所有学生
	fmt.Println("\n3. 所有学生信息")
	allStudents := sm.GetAllStudents()
	for _, student := range allStudents {
		printStudent(student)
		if avg, err := sm.GetAverageGrade(student.ID); err == nil {
			fmt.Printf("  平均成绩: %.2f\n", avg)
		}
		fmt.Println()
	}

	// 4. 搜索学生
	fmt.Println("4. 搜索学生 (搜索 '张')")
	searchResults := sm.SearchByName("张")
	for _, student := range searchResults {
		printStudent(student)
	}

	// 5. 成绩排行榜
	fmt.Println("\n5. 成绩排行榜")
	ranking := sm.GetRanking()
	for i, student := range ranking {
		avg, _ := sm.GetAverageGrade(student.ID)
		fmt.Printf("第%d名: %s (平均成绩: %.2f)\n", i+1, student.Name, avg)
	}

	// 6. 更新学生信息
	fmt.Println("\n6. 更新学生信息")
	err := sm.UpdateStudent(1, "张三丰", 22, "zhangsan_new@example.com")
	if err != nil {
		fmt.Printf("更新失败: %v\n", err)
	} else {
		fmt.Println("成功更新学生信息")
		if student, err := sm.GetStudent(1); err == nil {
			printStudent(student)
		}
	}

	// 7. 统计信息
	fmt.Println("\n7. 统计信息")
	stats := sm.GetStatistics()
	printStatistics(stats)

	// 8. 错误处理演示
	fmt.Println("\n8. 错误处理演示")

	// 尝试添加无效学生
	_, err = sm.AddStudent("", 25, "invalid-email")
	if err != nil {
		fmt.Printf("预期错误: %v\n", err)
	}

	// 尝试获取不存在的学生
	_, err = sm.GetStudent(999)
	if err != nil {
		fmt.Printf("预期错误: %v\n", err)
	}

	// 尝试添加无效成绩
	err = sm.AddGrade(1, "体育", 150)
	if err != nil {
		fmt.Printf("预期错误: %v\n", err)
	}

	fmt.Println("\n=== 学生管理系统演示完成 ===")
}
