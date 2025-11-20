package config

import (
	"log"
	"os"
	"strconv"
)

// Config 应用配置结构体
type Config struct {
	Server   ServerConfig   `json:"server"`   // 服务器配置
	Database DatabaseConfig `json:"database"` // 数据库配置
	JWT      JWTConfig      `json:"jwt"`      // JWT配置
}

// ServerConfig 服务器配置
type ServerConfig struct {
	Mode string `json:"mode"` // 运行模式: debug, release, test
	Port string `json:"port"` // 端口号
}

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	Driver   string `json:"driver"`   // 数据库驱动
	Host     string `json:"host"`     // 数据库主机
	Port     int    `json:"port"`     // 数据库端口
	Database string `json:"database"` // 数据库名称
	Username string `json:"username"` // 用户名
	Password string `json:"password"` // 密码
}

// JWTConfig JWT配置
type JWTConfig struct {
	Secret     string `json:"secret"`      // JWT密钥
	ExpireTime int    `json:"expire_time"` // 过期时间(小时)
}

// Load 加载配置
func Load() *Config {
	// 设置默认配置
	cfg := &Config{
		Server: ServerConfig{
			Mode: getEnv("GIN_MODE", "debug"),
			Port: getEnv("SERVER_PORT", "8080"),
		},
		Database: DatabaseConfig{
			Driver:   getEnv("DB_DRIVER", "mysql"),
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnvInt("DB_PORT", 3306),
			Database: getEnv("DB_NAME", "gin_study"),
			Username: getEnv("DB_USER", "root"),
			Password: getEnv("DB_PASSWORD", ""),
		},
		JWT: JWTConfig{
			Secret:     getEnv("JWT_SECRET", "your-secret-key"),
			ExpireTime: getEnvInt("JWT_EXPIRE_TIME", 24),
		},
	}
	
	log.Printf("配置加载完成，运行模式: %s", cfg.Server.Mode)
	return cfg
}

// getEnv 获取环境变量，如果不存在则返回默认值
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvInt 获取环境变量并转换为整数，如果不存在或转换失败则返回默认值
func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}