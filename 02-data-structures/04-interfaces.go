package main

import (
	"fmt"
	"math"
)

// 接口学习

// 1. 基本接口定义
type Shape interface {
	Area() float64
	Perimeter() float64
}

// 2. 更复杂的接口
type Drawable interface {
	Draw() string
}

type Movable interface {
	Move(x, y float64)
	GetPosition() (float64, float64)
}

// 3. 接口组合
type GameObject interface {
	Shape
	Drawable
	Movable
}

// 4. 实现接口的结构体

// 矩形
type Rectangle struct {
	Width  float64
	Height float64
	X, Y   float64
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

func (r Rectangle) Draw() string {
	return fmt.Sprintf("绘制矩形: 宽度=%.1f, 高度=%.1f", r.Width, r.Height)
}

func (r *Rectangle) Move(x, y float64) {
	r.X = x
	r.Y = y
}

func (r Rectangle) GetPosition() (float64, float64) {
	return r.X, r.Y
}

// 圆形
type Circle struct {
	Radius float64
	X, Y   float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func (c Circle) Perimeter() float64 {
	return 2 * math.Pi * c.Radius
}

func (c Circle) Draw() string {
	return fmt.Sprintf("绘制圆形: 半径=%.1f", c.Radius)
}

func (c *Circle) Move(x, y float64) {
	c.X = x
	c.Y = y
}

func (c Circle) GetPosition() (float64, float64) {
	return c.X, c.Y
}

// 5. 空接口示例
func printAnything(value interface{}) {
	fmt.Printf("值: %v, 类型: %T\n", value, value)
}

// 6. 类型断言和类型开关
func describeValue(value interface{}) {
	switch v := value.(type) {
	case int:
		fmt.Printf("这是一个整数: %d\n", v)
	case string:
		fmt.Printf("这是一个字符串: %s\n", v)
	case bool:
		fmt.Printf("这是一个布尔值: %t\n", v)
	case Rectangle:
		fmt.Printf("这是一个矩形: %+v\n", v)
	case Circle:
		fmt.Printf("这是一个圆形: %+v\n", v)
	case Shape:
		fmt.Printf("这是一个形状，面积: %.2f\n", v.Area())
	default:
		fmt.Printf("未知类型: %T\n", v)
	}
}

// 7. 接口作为参数的函数
func calculateShapeInfo(s Shape) {
	fmt.Printf("面积: %.2f, 周长: %.2f\n", s.Area(), s.Perimeter())
}

func drawShape(d Drawable) {
	fmt.Println(d.Draw())
}

func moveAndShow(obj GameObject, x, y float64) {
	fmt.Printf("移动前位置: %.1f, %.1f\n", obj.GetPosition())
	obj.Move(x, y)
	fmt.Printf("移动后位置: %.1f, %.1f\n", obj.GetPosition())
	fmt.Println(obj.Draw())
}

// 8. 接口切片
func processShapes(shapes []Shape) {
	totalArea := 0.0
	for i, shape := range shapes {
		fmt.Printf("形状 %d:\n", i+1)
		calculateShapeInfo(shape)
		totalArea += shape.Area()
	}
	fmt.Printf("总面积: %.2f\n", totalArea)
}

// 9. 自定义错误接口实现
type ValidationError struct {
	Field   string
	Message string
}

func (e ValidationError) Error() string {
	return fmt.Sprintf("验证错误 [%s]: %s", e.Field, e.Message)
}

func validateAge(age int) error {
	if age < 0 {
		return ValidationError{
			Field:   "age",
			Message: "年龄不能为负数",
		}
	}
	if age > 150 {
		return ValidationError{
			Field:   "age",
			Message: "年龄不能超过150岁",
		}
	}
	return nil
}

func main() {
	// 1. 基本接口使用
	fmt.Println("=== 基本接口使用 ===")

	rect := Rectangle{Width: 10, Height: 5}
	circle := Circle{Radius: 3}

	fmt.Println("矩形信息:")
	calculateShapeInfo(rect)

	fmt.Println("圆形信息:")
	calculateShapeInfo(circle)

	// 2. 接口切片
	fmt.Println("\n=== 接口切片 ===")

	shapes := []Shape{
		Rectangle{Width: 4, Height: 6},
		Circle{Radius: 2.5},
		Rectangle{Width: 3, Height: 3},
	}

	processShapes(shapes)

	// 3. 接口组合使用
	fmt.Println("\n=== 接口组合 ===")

	gameRect := &Rectangle{Width: 8, Height: 4, X: 0, Y: 0}
	gameCircle := &Circle{Radius: 3, X: 5, Y: 5}

	fmt.Println("游戏矩形:")
	moveAndShow(gameRect, 10, 15)

	fmt.Println("\n游戏圆形:")
	moveAndShow(gameCircle, 20, 25)

	// 4. 空接口使用
	fmt.Println("\n=== 空接口使用 ===")

	printAnything(42)
	printAnything("Hello, Go!")
	printAnything(true)
	printAnything(rect)
	printAnything([]int{1, 2, 3})

	// 5. 类型断言
	fmt.Println("\n=== 类型断言 ===")

	var shape Shape = Rectangle{Width: 5, Height: 3}

	// 安全的类型断言
	if rect, ok := shape.(Rectangle); ok {
		fmt.Printf("这是一个矩形: 宽度=%.1f, 高度=%.1f\n", rect.Width, rect.Height)
	}

	// 类型断言失败的例子
	if _, ok := shape.(Circle); !ok {
		fmt.Println("这不是一个圆形")
	}

	// 6. 类型开关
	fmt.Println("\n=== 类型开关 ===")

	values := []interface{}{
		42,
		"Hello",
		true,
		Rectangle{Width: 2, Height: 3},
		Circle{Radius: 1.5},
		[]int{1, 2, 3},
	}

	for _, value := range values {
		describeValue(value)
	}

	// 7. 接口的零值
	fmt.Println("\n=== 接口零值 ===")

	var s Shape
	fmt.Printf("零值接口: %v, 是否为nil: %t\n", s, s == nil)

	// 给接口赋值
	s = Rectangle{Width: 1, Height: 1}
	fmt.Printf("赋值后接口: %v, 是否为nil: %t\n", s, s == nil)

	// 8. 错误接口实现
	fmt.Println("\n=== 错误接口实现 ===")

	ages := []int{25, -5, 200, 30}
	for _, age := range ages {
		if err := validateAge(age); err != nil {
			fmt.Printf("年龄 %d 验证失败: %v\n", age, err)
		} else {
			fmt.Printf("年龄 %d 验证通过\n", age)
		}
	}

	// 9. 接口的多态性
	fmt.Println("\n=== 多态性演示 ===")

	drawables := []Drawable{
		Rectangle{Width: 6, Height: 4},
		Circle{Radius: 2},
	}

	for i, drawable := range drawables {
		fmt.Printf("绘制对象 %d: %s\n", i+1, drawable.Draw())
	}

	// 10. 接口嵌套
	fmt.Println("\n=== 接口嵌套 ===")

	// 定义一个包含多个接口的复合接口
	type ComplexShape interface {
		Shape
		fmt.Stringer // 嵌入标准库的Stringer接口
	}

	// 为Rectangle实现String方法
	fmt.Printf("矩形字符串表示: %s\n", rect.String())
}

// 为Rectangle实现String方法
func (r Rectangle) String() string {
	return fmt.Sprintf("Rectangle{Width: %.1f, Height: %.1f}", r.Width, r.Height)
}
