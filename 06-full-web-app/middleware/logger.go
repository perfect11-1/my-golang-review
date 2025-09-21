// 日志中间件
package middleware

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
)

// LoggerMiddleware 自定义日志中间件
func LoggerMiddleware() gin.HandlerFunc {
	return gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
		return fmt.Sprintf("[%s] %s %s %s %d %s %s\n",
			param.TimeStamp.Format("2006-01-02 15:04:05"),
			param.ClientIP,
			param.Method,
			param.Path,
			param.StatusCode,
			param.Latency,
			param.ErrorMessage,
		)
	})
}

// RequestLoggerMiddleware 请求日志中间件
func RequestLoggerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery

		// 处理请求
		c.Next()

		// 记录日志
		end := time.Now()
		latency := end.Sub(start)

		clientIP := c.ClientIP()
		method := c.Request.Method
		statusCode := c.Writer.Status()
		bodySize := c.Writer.Size()

		if raw != "" {
			path = path + "?" + raw
		}

		// 根据状态码选择日志级别
		logLevel := "INFO"
		if statusCode >= 400 && statusCode < 500 {
			logLevel = "WARN"
		} else if statusCode >= 500 {
			logLevel = "ERROR"
		}

		fmt.Printf("[%s] [%s] %s %s %s %d %d %v\n",
			end.Format("2006-01-02 15:04:05"),
			logLevel,
			clientIP,
			method,
			path,
			statusCode,
			bodySize,
			latency,
		)
	}
}

// ErrorLoggerMiddleware 错误日志中间件
func ErrorLoggerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		// 记录错误
		if len(c.Errors) > 0 {
			for _, err := range c.Errors {
				fmt.Printf("[ERROR] %s %s: %s\n",
					time.Now().Format("2006-01-02 15:04:05"),
					c.Request.URL.Path,
					err.Error(),
				)
			}
		}
	}
}
