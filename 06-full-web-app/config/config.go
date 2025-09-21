// 配置管理模块
package config

import (
	"fmt"
	"os"
	"strconv"
)

// Config 应用配置结构
type Config struct {
	// 服务器配置
	Server ServerConfig `json:"server"`
	
	// 数据库配置
	Database DatabaseConfig `json:"database"`
	
	// JWT 配置
	JWT JWTConfig `json:"jwt"`
	
	// 上传配置
	Upload UploadConfig `json:"upload"`
}

// ServerConfig 服务器配置
type ServerConfig struct {
	Host string `json:"host"`
	Port int    `json:"port"`
	Mode string `json:"mode"` // debug, release, test
}

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	Driver   string `json:"driver"`   // sqlite, postgres, mysql
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Username string `json:"username"`
	Password string `json:"password"`
	Database string `json:"database"`
	SSLMode  string `json:"ssl_mode"`
}

// JWTConfig JWT 配置
type JWTConfig struct {
	Secret     string `json:"secret"`
	ExpireTime int    `json:"expire_time"` // 小时
}

// UploadConfig 上传配置
type UploadConfig struct {
	MaxSize   int64  `json:"max_size"`   // 字节
	AllowExts string `json:"allow_exts"` // 允许的文件扩展名
	SavePath  string `json:"save_path"`  // 保存路径
}

var AppConfig *Config

// LoadConfig 加载配置
func LoadConfig() error {
	AppConfig = &Config{
		Server: ServerConfig{
			Host: getEnv("SERVER_HOST", "localhost"),
			Port: getEnvInt("SERVER_PORT", 8080),
			Mode: getEnv("GIN_MODE", "debug"),
		},
		Database: DatabaseConfig{
			Driver:   getEnv("DB_DRIVER", "sqlite"),
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnvInt("DB_PORT", 5432),
			Username: getEnv("DB_USERNAME", ""),
			Password: getEnv("DB_PASSWORD", ""),
			Database: getEnv("DB_DATABASE", "blog.db"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
		},
		JWT: JWTConfig{
			Secret:     getEnv("JWT_SECRET", "your-secret-key-change-in-production"),
			ExpireTime: getEnvInt("JWT_EXPIRE_TIME", 24),
		},
		Upload: UploadConfig{
			MaxSize:   getEnvInt64("UPLOAD_MAX_SIZE", 10*1024*1024), // 10MB
			AllowExts: getEnv("UPLOAD_ALLOW_EXTS", ".jpg,.jpeg,.png,.gif,.pdf,.doc,.docx"),
			SavePath:  getEnv("UPLOAD_SAVE_PATH", "./uploads"),
		},
	}
	
	return nil
}

// GetDSN 获取数据库连接字符串
func (c *Config) GetDSN() string {
	switch c.Database.Driver {
	case "sqlite":
		return c.Database.Database
	case "postgres":
		return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
			c.Database.Host,
			c.Database.Port,
			c.Database.Username,
			c.Database.Password,
			c.Database.Database,
			c.Database.SSLMode,
		)
	case "mysql":
		return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
			c.Database.Username,
			c.Database.Password,
			c.Database.Host,
			c.Database.Port,
			c.Database.Database,
		)
	default:
		return c.Database.Database
	}
}

// GetServerAddr 获取服务器地址
func (c *Config) GetServerAddr() string {
	return fmt.Sprintf("%s:%d", c.Server.Host, c.Server.Port)
}

// 辅助函数：获取环境变量（字符串）
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// 辅助函数：获取环境变量（整数）
func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

// 辅助函数：获取环境变量（int64）
func getEnvInt64(key string, defaultValue int64) int64 {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.ParseInt(value, 10, 64); err == nil {
			return intValue
		}
	}
	return defaultValue
}

// IsDevelopment 是否为开发模式
func (c *Config) IsDevelopment() bool {
	return c.Server.Mode == "debug"
}

// IsProduction 是否为生产模式
func (c *Config) IsProduction() bool {
	return c.Server.Mode == "release"
}

// ValidateConfig 验证配置
func (c *Config) ValidateConfig() error {
	if c.JWT.Secret == "your-secret-key-change-in-production" && c.IsProduction() {
		return fmt.Errorf("请在生产环境中更改 JWT 密钥")
	}
	
	if c.Server.Port < 1 || c.Server.Port > 65535 {
		return fmt.Errorf("无效的服务器端口: %d", c.Server.Port)
	}
	
	return nil
}