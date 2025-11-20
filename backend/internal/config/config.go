package config

import (
	"os"
	"strconv"
)

// Config 应用配置结构体
// 包含了所有的应用配置参数
type Config struct {
	// 服务端口号
	Port int
	// 数据库路径
	DBPath string
	// JWT 密钥
	JWTSecret string
	// 应用环境 (dev, prod)
	Environment string
	// 是否启用 CORS
	CORSEnabled bool
	// 允许的 CORS 源
	CORSOrigins []string
	// 日志级别
	LogLevel string
}

// LoadConfig 从环境变量加载配置
// 如果环境变量未设置，将使用默认值
func LoadConfig() *Config {
	port := getEnvInt("PORT", 8080)
	dbPath := getEnv("DB_PATH", "./app.db")
	jwtSecret := getEnv("JWT_SECRET", "your-secret-key-change-in-production")
	environment := getEnv("ENVIRONMENT", "dev")
	logLevel := getEnv("LOG_LEVEL", "info")

	return &Config{
		Port:        port,
		DBPath:      dbPath,
		JWTSecret:   jwtSecret,
		Environment: environment,
		CORSEnabled: true,
		CORSOrigins: []string{"*"},
		LogLevel:    logLevel,
	}
}

// getEnv 从环境变量获取字符串值
// 如果未设置则返回默认值
func getEnv(key, defaultVal string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultVal
}

// getEnvInt 从环境变量获取整数值
// 如果未设置或转换失败则返回默认值
func getEnvInt(key string, defaultVal int) int {
	value, exists := os.LookupEnv(key)
	if !exists {
		return defaultVal
	}

	intVal, err := strconv.Atoi(value)
	if err != nil {
		return defaultVal
	}

	return intVal
}
