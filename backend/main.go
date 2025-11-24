package main

import (
	"fmt"
	"log"
	"os"

	"github.com/example/flutter-go-hybrid/internal/config"
	"github.com/example/flutter-go-hybrid/internal/db"
	"github.com/example/flutter-go-hybrid/internal/server"
	"github.com/joho/godotenv"
	"go.uber.org/zap"
)

func main() {
	// 加载环境变量
	// 如果 .env 文件不存在，会被忽略
	_ = godotenv.Load()

	// 初始化日志系统
	logger, err := zap.NewProduction()
	if err != nil {
		log.Fatalf("初始化日志失败: %v", err)
	}
	defer logger.Sync()

	// 加载配置
	cfg := config.LoadConfig()
	logger.Info("配置加载成功", zap.Any("config", cfg))

	// 初始化数据库
	database, err := db.InitDB(cfg)
	if err != nil {
		logger.Fatal("数据库初始化失败", zap.Error(err))
	}
	logger.Info("数据库初始化成功")

	// 创建 HTTP 服务器
	srv := server.NewServer(database, logger, cfg)

	// 启动服务器
	addr := fmt.Sprintf(":%d", cfg.Port)
	logger.Info("启动服务器", zap.String("地址", addr))

	if err := srv.Run(addr); err != nil {
		logger.Fatal("服务器启动失败", zap.Error(err))
	}
}
