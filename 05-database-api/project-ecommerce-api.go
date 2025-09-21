// 第五阶段项目：电商 API 系统
// 这是一个完整的电商 API 项目，展示了数据库操作、API 设计和业务逻辑的综合应用

package main

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// 数据库模型定义
type Product struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"size:200;not null" json:"name"`
	Description string    `gorm:"type:text" json:"description"`
	Price       float64   `gorm:"not null" json:"price"`
	Stock       int       `gorm:"not null;default:0" json:"stock"`
	CategoryID  uint      `gorm:"not null;index" json:"category_id"`
	ImageURL    string    `gorm:"size:500" json:"image_url"`
	Status      string    `gorm:"size:20;default:active" json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	// 关联
	Category Category `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
	Orders   []Order  `gorm:"many2many:order_items;" json:"orders,omitempty"`
}

type Category struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"size:100;not null;uniqueIndex" json:"name"`
	Description string    `gorm:"type:text" json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	// 关联
	Products []Product `gorm:"foreignKey:CategoryID" json:"products,omitempty"`
}

type Customer struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"size:100;not null" json:"name"`
	Email     string    `gorm:"size:100;not null;uniqueIndex" json:"email"`
	Phone     string    `gorm:"size:20" json:"phone"`
	Address   string    `gorm:"type:text" json:"address"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// 关联
	Orders []Order `gorm:"foreignKey:CustomerID" json:"orders,omitempty"`
}

type Order struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	CustomerID uint      `gorm:"not null;index" json:"customer_id"`
	TotalPrice float64   `gorm:"not null" json:"total_price"`
	Status     string    `gorm:"size:20;default:pending" json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	// 关联
	Customer Customer    `gorm:"foreignKey:CustomerID" json:"customer,omitempty"`
	Items    []OrderItem `gorm:"foreignKey:OrderID" json:"items,omitempty"`
	Products []Product   `gorm:"many2many:order_items;" json:"products,omitempty"`
}

type OrderItem struct {
	ID        uint    `gorm:"primaryKey" json:"id"`
	OrderID   uint    `gorm:"not null;index" json:"order_id"`
	ProductID uint    `gorm:"not null;index" json:"product_id"`
	Quantity  int     `gorm:"not null" json:"quantity"`
	Price     float64 `gorm:"not null" json:"price"`

	// 关联
	Order   Order   `gorm:"foreignKey:OrderID" json:"order,omitempty"`
	Product Product `gorm:"foreignKey:ProductID" json:"product,omitempty"`
}

var db *gorm.DB

// 初始化数据库
func initEcommerceDB() error {
	var err error

	db, err = gorm.Open(sqlite.Open("ecommerce.db"), &gorm.Config{})
	if err != nil {
		return fmt.Errorf("连接数据库失败: %v", err)
	}

	// 自动迁移
	err = db.AutoMigrate(&Product{}, &Category{}, &Customer{}, &Order{}, &OrderItem{})
	if err != nil {
		return fmt.Errorf("数据库迁移失败: %v", err)
	}

	// 创建示例数据
	createEcommerceSampleData()

	fmt.Println("电商数据库初始化完成")
	return nil
}

// 创建示例数据
func createEcommerceSampleData() {
	var count int64
	db.Model(&Category{}).Count(&count)
	if count > 0 {
		return
	}

	// 创建分类
	categories := []Category{
		{Name: "电子产品", Description: "手机、电脑、数码产品"},
		{Name: "服装", Description: "男装、女装、童装"},
		{Name: "家居", Description: "家具、装饰、生活用品"},
		{Name: "图书", Description: "小说、教材、工具书"},
	}
	db.Create(&categories)

	// 创建产品
	products := []Product{
		{Name: "iPhone 15", Description: "最新款苹果手机", Price: 5999.00, Stock: 50, CategoryID: categories[0].ID, Status: "active"},
		{Name: "MacBook Pro", Description: "专业笔记本电脑", Price: 12999.00, Stock: 20, CategoryID: categories[0].ID, Status: "active"},
		{Name: "休闲T恤", Description: "纯棉舒适T恤", Price: 99.00, Stock: 100, CategoryID: categories[1].ID, Status: "active"},
		{Name: "牛仔裤", Description: "经典款牛仔裤", Price: 299.00, Stock: 80, CategoryID: categories[1].ID, Status: "active"},
		{Name: "办公椅", Description: "人体工学办公椅", Price: 899.00, Stock: 30, CategoryID: categories[2].ID, Status: "active"},
		{Name: "Go语言实战", Description: "Go编程入门教程", Price: 79.00, Stock: 200, CategoryID: categories[3].ID, Status: "active"},
	}
	db.Create(&products)

	// 创建客户
	customers := []Customer{
		{Name: "张三", Email: "zhangsan@example.com", Phone: "13800138001", Address: "北京市朝阳区"},
		{Name: "李四", Email: "lisi@example.com", Phone: "13800138002", Address: "上海市浦东新区"},
		{Name: "王五", Email: "wangwu@example.com", Phone: "13800138003", Address: "广州市天河区"},
	}
	db.Create(&customers)

	fmt.Println("电商示例数据创建完成")
}

// API 响应结构
type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// 成功响应
func successResponse(c *gin.Context, message string, data interface{}) {
	c.JSON(http.StatusOK, APIResponse{
		Success: true,
		Message: message,
		Data:    data,
	})
}

// 错误响应
func errorResponse(c *gin.Context, statusCode int, message string) {
	c.JSON(statusCode, APIResponse{
		Success: false,
		Message: message,
	})
}

// 产品 API 处理器
func getProductsHandler(c *gin.Context) {
	var products []Product

	// 获取查询参数
	category := c.Query("category")
	status := c.Query("status")

	query := db.Preload("Category")

	if category != "" {
		query = query.Joins("JOIN categories ON categories.id = products.category_id").
			Where("categories.name = ?", category)
	}

	if status != "" {
		query = query.Where("products.status = ?", status)
	} else {
		query = query.Where("products.status = ?", "active")
	}

	if err := query.Find(&products).Error; err != nil {
		errorResponse(c, http.StatusInternalServerError, "获取产品列表失败")
		return
	}

	successResponse(c, "获取产品列表成功", products)
}

func getProductHandler(c *gin.Context) {
	id := c.Param("id")

	var product Product
	if err := db.Preload("Category").First(&product, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			errorResponse(c, http.StatusNotFound, "产品不存在")
			return
		}
		errorResponse(c, http.StatusInternalServerError, "获取产品失败")
		return
	}

	successResponse(c, "获取产品成功", product)
}

func createProductHandler(c *gin.Context) {
	var product Product
	if err := c.ShouldBindJSON(&product); err != nil {
		errorResponse(c, http.StatusBadRequest, "JSON 解析失败: "+err.Error())
		return
	}

	// 验证分类是否存在
	var category Category
	if err := db.First(&category, product.CategoryID).Error; err != nil {
		errorResponse(c, http.StatusBadRequest, "分类不存在")
		return
	}

	if err := db.Create(&product).Error; err != nil {
		errorResponse(c, http.StatusInternalServerError, "创建产品失败")
		return
	}

	successResponse(c, "产品创建成功", product)
}

// 订单 API 处理器
func createOrderHandler(c *gin.Context) {
	var orderData struct {
		CustomerID uint `json:"customer_id" binding:"required"`
		Items      []struct {
			ProductID uint `json:"product_id" binding:"required"`
			Quantity  int  `json:"quantity" binding:"required,min=1"`
		} `json:"items" binding:"required,min=1"`
	}

	if err := c.ShouldBindJSON(&orderData); err != nil {
		errorResponse(c, http.StatusBadRequest, "订单数据格式错误: "+err.Error())
		return
	}

	// 验证客户是否存在
	var customer Customer
	if err := db.First(&customer, orderData.CustomerID).Error; err != nil {
		errorResponse(c, http.StatusBadRequest, "客户不存在")
		return
	}

	// 开始事务
	tx := db.Begin()

	// 创建订单
	order := Order{
		CustomerID: orderData.CustomerID,
		Status:     "pending",
	}

	if err := tx.Create(&order).Error; err != nil {
		tx.Rollback()
		errorResponse(c, http.StatusInternalServerError, "创建订单失败")
		return
	}

	var totalPrice float64

	// 创建订单项
	for _, item := range orderData.Items {
		var product Product
		if err := tx.First(&product, item.ProductID).Error; err != nil {
			tx.Rollback()
			errorResponse(c, http.StatusBadRequest, fmt.Sprintf("产品 %d 不存在", item.ProductID))
			return
		}

		// 检查库存
		if product.Stock < item.Quantity {
			tx.Rollback()
			errorResponse(c, http.StatusBadRequest, fmt.Sprintf("产品 %s 库存不足", product.Name))
			return
		}

		// 创建订单项
		orderItem := OrderItem{
			OrderID:   order.ID,
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
			Price:     product.Price,
		}

		if err := tx.Create(&orderItem).Error; err != nil {
			tx.Rollback()
			errorResponse(c, http.StatusInternalServerError, "创建订单项失败")
			return
		}

		// 更新库存
		if err := tx.Model(&product).Update("stock", product.Stock-item.Quantity).Error; err != nil {
			tx.Rollback()
			errorResponse(c, http.StatusInternalServerError, "更新库存失败")
			return
		}

		totalPrice += product.Price * float64(item.Quantity)
	}

	// 更新订单总价
	if err := tx.Model(&order).Update("total_price", totalPrice).Error; err != nil {
		tx.Rollback()
		errorResponse(c, http.StatusInternalServerError, "更新订单总价失败")
		return
	}

	// 提交事务
	if err := tx.Commit().Error; err != nil {
		errorResponse(c, http.StatusInternalServerError, "订单创建失败")
		return
	}

	// 重新查询订单详情
	var createdOrder Order
	db.Preload("Customer").Preload("Items.Product").First(&createdOrder, order.ID)

	successResponse(c, "订单创建成功", createdOrder)
}

func getOrdersHandler(c *gin.Context) {
	customerIDStr := c.Query("customer_id")

	query := db.Preload("Customer").Preload("Items.Product")

	if customerIDStr != "" {
		customerID, err := strconv.Atoi(customerIDStr)
		if err != nil {
			errorResponse(c, http.StatusBadRequest, "客户ID格式错误")
			return
		}
		query = query.Where("customer_id = ?", customerID)
	}

	var orders []Order
	if err := query.Order("created_at DESC").Find(&orders).Error; err != nil {
		errorResponse(c, http.StatusInternalServerError, "获取订单列表失败")
		return
	}

	successResponse(c, "获取订单列表成功", orders)
}

// 统计 API
func getStatsHandler(c *gin.Context) {
	stats := make(map[string]interface{})

	// 产品统计
	var productCount int64
	db.Model(&Product{}).Where("status = ?", "active").Count(&productCount)
	stats["total_products"] = productCount

	// 订单统计
	var orderCount int64
	db.Model(&Order{}).Count(&orderCount)
	stats["total_orders"] = orderCount

	// 客户统计
	var customerCount int64
	db.Model(&Customer{}).Count(&customerCount)
	stats["total_customers"] = customerCount

	// 总销售额
	var totalRevenue float64
	db.Model(&Order{}).Select("COALESCE(SUM(total_price), 0)").Row().Scan(&totalRevenue)
	stats["total_revenue"] = totalRevenue

	// 热门产品
	var popularProducts []struct {
		ProductID   uint    `json:"product_id"`
		ProductName string  `json:"product_name"`
		TotalSold   int     `json:"total_sold"`
		Revenue     float64 `json:"revenue"`
	}

	db.Raw(`
		SELECT 
			p.id as product_id,
			p.name as product_name,
			COALESCE(SUM(oi.quantity), 0) as total_sold,
			COALESCE(SUM(oi.quantity * oi.price), 0) as revenue
		FROM products p
		LEFT JOIN order_items oi ON p.id = oi.product_id
		WHERE p.status = 'active'
		GROUP BY p.id, p.name
		ORDER BY total_sold DESC
		LIMIT 5
	`).Scan(&popularProducts)

	stats["popular_products"] = popularProducts

	successResponse(c, "获取统计信息成功", stats)
}

func main() {
	fmt.Println("=== 电商 API 系统 ===")

	// 初始化数据库
	if err := initEcommerceDB(); err != nil {
		log.Fatal(err)
	}

	// 获取数据库连接
	sqlDB, _ := db.DB()
	defer sqlDB.Close()

	// 创建 Gin 实例
	r := gin.Default()

	// API 路由组
	api := r.Group("/api/v1")
	{
		// 产品路由
		products := api.Group("/products")
		{
			products.GET("", getProductsHandler)
			products.GET("/:id", getProductHandler)
			products.POST("", createProductHandler)
		}

		// 订单路由
		orders := api.Group("/orders")
		{
			orders.GET("", getOrdersHandler)
			orders.POST("", createOrderHandler)
		}

		// 统计路由
		api.GET("/stats", getStatsHandler)
	}

	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		successResponse(c, "电商系统运行正常", map[string]interface{}{
			"status":    "healthy",
			"timestamp": time.Now().Unix(),
		})
	})

	fmt.Println("电商 API 服务器启动在 http://localhost:8080")
	fmt.Println()
	fmt.Println("API 端点:")
	fmt.Println("  GET    /api/v1/products       - 获取产品列表")
	fmt.Println("  GET    /api/v1/products/:id   - 获取产品详情")
	fmt.Println("  POST   /api/v1/products       - 创建产品")
	fmt.Println("  GET    /api/v1/orders         - 获取订单列表")
	fmt.Println("  POST   /api/v1/orders         - 创建订单")
	fmt.Println("  GET    /api/v1/stats          - 获取统计信息")
	fmt.Println("  GET    /health                - 健康检查")
	fmt.Println()
	fmt.Println("示例请求:")
	fmt.Println("  curl http://localhost:8080/api/v1/products")
	fmt.Println("  curl http://localhost:8080/api/v1/stats")
	fmt.Println()
	fmt.Println("按 Ctrl+C 停止服务器")

	// 启动服务器
	if err := r.Run(":8080"); err != nil {
		log.Fatal("服务器启动失败:", err)
	}
}
