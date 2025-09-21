package main

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

// 用户结构体
type User struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Age       int       `json:"age"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// 数据库连接
var db *sql.DB

// 初始化数据库
func initDatabase() error {
	var err error

	// 连接 SQLite 数据库
	db, err = sql.Open("sqlite3", "./users.db")
	if err != nil {
		return fmt.Errorf("打开数据库失败: %v", err)
	}

	// 测试连接
	if err = db.Ping(); err != nil {
		return fmt.Errorf("连接数据库失败: %v", err)
	}

	// 设置连接池参数
	db.SetMaxOpenConns(25)                 // 最大打开连接数
	db.SetMaxIdleConns(25)                 // 最大空闲连接数
	db.SetConnMaxLifetime(5 * time.Minute) // 连接最大生存时间

	fmt.Println("数据库连接成功")
	return nil
}

// 创建表
func createTables() error {
	createUserTable := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		email TEXT UNIQUE NOT NULL,
		age INTEGER,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);`

	_, err := db.Exec(createUserTable)
	if err != nil {
		return fmt.Errorf("创建用户表失败: %v", err)
	}

	fmt.Println("数据表创建成功")
	return nil
}

// 插入用户 - 基础版本
func insertUser(name, email string, age int) (int64, error) {
	query := `
		INSERT INTO users (name, email, age, created_at, updated_at) 
		VALUES (?, ?, ?, ?, ?)`

	now := time.Now()
	result, err := db.Exec(query, name, email, age, now, now)
	if err != nil {
		return 0, fmt.Errorf("插入用户失败: %v", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("获取插入ID失败: %v", err)
	}

	return id, nil
}

// 插入用户 - 使用预处理语句
func insertUserPrepared(name, email string, age int) (int64, error) {
	stmt, err := db.Prepare(`
		INSERT INTO users (name, email, age, created_at, updated_at) 
		VALUES (?, ?, ?, ?, ?)`)
	if err != nil {
		return 0, fmt.Errorf("准备语句失败: %v", err)
	}
	defer stmt.Close()

	now := time.Now()
	result, err := stmt.Exec(name, email, age, now, now)
	if err != nil {
		return 0, fmt.Errorf("执行插入失败: %v", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("获取插入ID失败: %v", err)
	}

	return id, nil
}

// 查询单个用户
func getUserByID(id int) (*User, error) {
	query := `SELECT id, name, email, age, created_at, updated_at FROM users WHERE id = ?`

	row := db.QueryRow(query, id)

	var user User
	err := row.Scan(&user.ID, &user.Name, &user.Email, &user.Age, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("用户不存在")
		}
		return nil, fmt.Errorf("查询用户失败: %v", err)
	}

	return &user, nil
}

// 查询用户列表
func getAllUsers() ([]User, error) {
	query := `SELECT id, name, email, age, created_at, updated_at FROM users ORDER BY created_at DESC`

	rows, err := db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("查询用户列表失败: %v", err)
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var user User
		err := rows.Scan(&user.ID, &user.Name, &user.Email, &user.Age, &user.CreatedAt, &user.UpdatedAt)
		if err != nil {
			return nil, fmt.Errorf("扫描用户数据失败: %v", err)
		}
		users = append(users, user)
	}

	// 检查遍历过程中的错误
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历结果集失败: %v", err)
	}

	return users, nil
}

// 分页查询用户
func getUsersWithPagination(page, limit int) ([]User, int, error) {
	// 计算偏移量
	offset := (page - 1) * limit

	// 查询总数
	var total int
	countQuery := `SELECT COUNT(*) FROM users`
	err := db.QueryRow(countQuery).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("查询用户总数失败: %v", err)
	}

	// 分页查询
	query := `
		SELECT id, name, email, age, created_at, updated_at 
		FROM users 
		ORDER BY created_at DESC 
		LIMIT ? OFFSET ?`

	rows, err := db.Query(query, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("分页查询失败: %v", err)
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var user User
		err := rows.Scan(&user.ID, &user.Name, &user.Email, &user.Age, &user.CreatedAt, &user.UpdatedAt)
		if err != nil {
			return nil, 0, fmt.Errorf("扫描用户数据失败: %v", err)
		}
		users = append(users, user)
	}

	return users, total, nil
}

// 搜索用户
func searchUsers(keyword string) ([]User, error) {
	query := `
		SELECT id, name, email, age, created_at, updated_at 
		FROM users 
		WHERE name LIKE ? OR email LIKE ?
		ORDER BY created_at DESC`

	searchPattern := "%" + keyword + "%"
	rows, err := db.Query(query, searchPattern, searchPattern)
	if err != nil {
		return nil, fmt.Errorf("搜索用户失败: %v", err)
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var user User
		err := rows.Scan(&user.ID, &user.Name, &user.Email, &user.Age, &user.CreatedAt, &user.UpdatedAt)
		if err != nil {
			return nil, fmt.Errorf("扫描用户数据失败: %v", err)
		}
		users = append(users, user)
	}

	return users, nil
}

// 更新用户
func updateUser(id int, name, email string, age int) error {
	query := `
		UPDATE users 
		SET name = ?, email = ?, age = ?, updated_at = ? 
		WHERE id = ?`

	result, err := db.Exec(query, name, email, age, time.Now(), id)
	if err != nil {
		return fmt.Errorf("更新用户失败: %v", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("获取影响行数失败: %v", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("用户不存在或无需更新")
	}

	return nil
}

// 删除用户
func deleteUser(id int) error {
	query := `DELETE FROM users WHERE id = ?`

	result, err := db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("删除用户失败: %v", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("获取影响行数失败: %v", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("用户不存在")
	}

	return nil
}

// 批量插入用户
func batchInsertUsers(users []User) error {
	// 开始事务
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("开始事务失败: %v", err)
	}

	// 准备语句
	stmt, err := tx.Prepare(`
		INSERT INTO users (name, email, age, created_at, updated_at) 
		VALUES (?, ?, ?, ?, ?)`)
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("准备语句失败: %v", err)
	}
	defer stmt.Close()

	// 批量插入
	now := time.Now()
	for _, user := range users {
		_, err = stmt.Exec(user.Name, user.Email, user.Age, now, now)
		if err != nil {
			tx.Rollback()
			return fmt.Errorf("插入用户 %s 失败: %v", user.Name, err)
		}
	}

	// 提交事务
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("提交事务失败: %v", err)
	}

	return nil
}

// 统计信息
func getUserStats() (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	// 总用户数
	var totalUsers int
	err := db.QueryRow("SELECT COUNT(*) FROM users").Scan(&totalUsers)
	if err != nil {
		return nil, fmt.Errorf("查询总用户数失败: %v", err)
	}
	stats["total_users"] = totalUsers

	// 平均年龄
	var avgAge float64
	err = db.QueryRow("SELECT AVG(age) FROM users WHERE age > 0").Scan(&avgAge)
	if err != nil && err != sql.ErrNoRows {
		return nil, fmt.Errorf("查询平均年龄失败: %v", err)
	}
	stats["average_age"] = avgAge

	// 最新注册用户
	var latestUser string
	err = db.QueryRow("SELECT name FROM users ORDER BY created_at DESC LIMIT 1").Scan(&latestUser)
	if err != nil && err != sql.ErrNoRows {
		return nil, fmt.Errorf("查询最新用户失败: %v", err)
	}
	stats["latest_user"] = latestUser

	// 年龄分布
	ageGroups := []struct {
		Label string
		Min   int
		Max   int
	}{
		{"18-25", 18, 25},
		{"26-35", 26, 35},
		{"36-45", 36, 45},
		{"46+", 46, 999},
	}

	ageDistribution := make(map[string]int)
	for _, group := range ageGroups {
		var count int
		query := "SELECT COUNT(*) FROM users WHERE age >= ? AND age <= ?"
		err = db.QueryRow(query, group.Min, group.Max).Scan(&count)
		if err != nil {
			return nil, fmt.Errorf("查询年龄分布失败: %v", err)
		}
		ageDistribution[group.Label] = count
	}
	stats["age_distribution"] = ageDistribution

	return stats, nil
}

// 演示数据库操作
func demonstrateOperations() {
	fmt.Println("\n=== 数据库操作演示 ===")

	// 1. 插入用户
	fmt.Println("\n1. 插入用户:")
	id1, err := insertUser("Alice", "alice@example.com", 25)
	if err != nil {
		log.Printf("插入用户失败: %v", err)
	} else {
		fmt.Printf("插入用户成功，ID: %d\n", id1)
	}

	id2, err := insertUserPrepared("Bob", "bob@example.com", 30)
	if err != nil {
		log.Printf("插入用户失败: %v", err)
	} else {
		fmt.Printf("插入用户成功，ID: %d\n", id2)
	}

	// 2. 批量插入
	fmt.Println("\n2. 批量插入用户:")
	batchUsers := []User{
		{Name: "Charlie", Email: "charlie@example.com", Age: 35},
		{Name: "David", Email: "david@example.com", Age: 28},
		{Name: "Eve", Email: "eve@example.com", Age: 32},
	}

	if err := batchInsertUsers(batchUsers); err != nil {
		log.Printf("批量插入失败: %v", err)
	} else {
		fmt.Println("批量插入成功")
	}

	// 3. 查询单个用户
	fmt.Println("\n3. 查询单个用户:")
	user, err := getUserByID(1)
	if err != nil {
		log.Printf("查询用户失败: %v", err)
	} else {
		fmt.Printf("用户信息: %+v\n", user)
	}

	// 4. 查询所有用户
	fmt.Println("\n4. 查询所有用户:")
	users, err := getAllUsers()
	if err != nil {
		log.Printf("查询用户列表失败: %v", err)
	} else {
		fmt.Printf("共找到 %d 个用户\n", len(users))
		for _, u := range users {
			fmt.Printf("- %s (%s), 年龄: %d\n", u.Name, u.Email, u.Age)
		}
	}

	// 5. 分页查询
	fmt.Println("\n5. 分页查询 (第1页，每页2条):")
	pageUsers, total, err := getUsersWithPagination(1, 2)
	if err != nil {
		log.Printf("分页查询失败: %v", err)
	} else {
		fmt.Printf("总共 %d 个用户，当前页 %d 个用户\n", total, len(pageUsers))
		for _, u := range pageUsers {
			fmt.Printf("- %s (%s)\n", u.Name, u.Email)
		}
	}

	// 6. 搜索用户
	fmt.Println("\n6. 搜索用户 (关键词: 'a'):")
	searchResults, err := searchUsers("a")
	if err != nil {
		log.Printf("搜索用户失败: %v", err)
	} else {
		fmt.Printf("搜索到 %d 个用户\n", len(searchResults))
		for _, u := range searchResults {
			fmt.Printf("- %s (%s)\n", u.Name, u.Email)
		}
	}

	// 7. 更新用户
	fmt.Println("\n7. 更新用户:")
	if err := updateUser(1, "Alice Smith", "alice.smith@example.com", 26); err != nil {
		log.Printf("更新用户失败: %v", err)
	} else {
		fmt.Println("用户更新成功")

		// 查看更新后的用户
		updatedUser, _ := getUserByID(1)
		if updatedUser != nil {
			fmt.Printf("更新后的用户: %s (%s), 年龄: %d\n",
				updatedUser.Name, updatedUser.Email, updatedUser.Age)
		}
	}

	// 8. 统计信息
	fmt.Println("\n8. 用户统计:")
	stats, err := getUserStats()
	if err != nil {
		log.Printf("获取统计信息失败: %v", err)
	} else {
		fmt.Printf("统计信息: %+v\n", stats)
	}

	// 9. 删除用户 (演示，实际可能不执行)
	fmt.Println("\n9. 删除操作演示 (不实际执行)")
	fmt.Println("deleteUser(999) - 删除不存在的用户")
	if err := deleteUser(999); err != nil {
		fmt.Printf("预期的错误: %v\n", err)
	}
}

func main() {
	fmt.Println("=== Go 数据库操作基础学习 ===")

	// 初始化数据库
	if err := initDatabase(); err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// 创建表
	if err := createTables(); err != nil {
		log.Fatal(err)
	}

	// 演示各种操作
	demonstrateOperations()

	fmt.Println("\n=== 学习要点总结 ===")
	fmt.Println("1. 数据库连接和连接池配置")
	fmt.Println("2. SQL 语句执行 (Exec, Query, QueryRow)")
	fmt.Println("3. 预处理语句的使用")
	fmt.Println("4. 事务处理")
	fmt.Println("5. 错误处理和资源管理")
	fmt.Println("6. 分页、搜索和统计查询")
	fmt.Println("7. 批量操作优化")

	fmt.Println("\n数据库文件保存在: ./users.db")
	fmt.Println("可以使用 SQLite 客户端查看数据")
}
