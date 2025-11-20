package main

import (
	"log"
	"gin-study-project/config"
	"gin-study-project/internal/middleware"
	"gin-study-project/routes"
	"github.com/gin-gonic/gin"
)

// @title Gin框架学习项目API
// @version 1.0
// @description 这是一个Gin框架学习项目的API文档
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost:8080
// @BasePath /api/v1

// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name Authorization
func main() {
	// 加载配置
	cfg := config.Load()
	
	// 设置Gin模式
	gin.SetMode(cfg.Server.Mode)
	
	// 创建Gin引擎
	r := gin.New()
	
	// 添加全局中间件
	r.Use(middleware.Logger())           // 日志中间件
	r.Use(middleware.Recovery())         // 恢复中间件
	r.Use(middleware.CORS())             // 跨域中间件
	
	// 设置路由
	routes.Setup(r)
	
	// 静态文件服务
	r.Static("/static", "./static")
	r.LoadHTMLGlob("templates/*")
	
	// 首页路由
	r.GET("/", func(c *gin.Context) {
		c.HTML(200, "index.html", gin.H{
			"title": "Gin框架学习项目",
		})
	})
	
	// 启动服务器
	log.Printf("服务器启动在端口: %s", cfg.Server.Port)
	log.Printf("访问地址: http://localhost:%s", cfg.Server.Port)
	log.Printf("API文档: http://localhost:%s/swagger/index.html", cfg.Server.Port)
	
	if err := r.Run(":" + cfg.Server.Port); err != nil {
		log.Fatalf("启动服务器失败: %v", err)
	}
}