package server

import (
	"github.com/example/flutter-go-hybrid/internal/config"
	"github.com/example/flutter-go-hybrid/internal/handlers"
	"github.com/example/flutter-go-hybrid/internal/middleware"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// Server HTTP 服务器结构体
// 包含数据库连接、日志和配置信息
type Server struct {
	// GORM 数据库连接
	db *gorm.DB
	// Zap 日志记录器
	logger *zap.Logger
	// 应用配置
	config *config.Config
	// Gin 路由引擎
	engine *gin.Engine
}

// NewServer 创建新的服务器实例
// 参数:
//   - db: 数据库连接对象
//   - logger: 日志记录器
//   - cfg: 应用配置
//
// 返回:
//   - *Server: 新创建的服务器实例
func NewServer(db *gorm.DB, logger *zap.Logger, cfg *config.Config) *Server {
	server := &Server{
		db:     db,
		logger: logger,
		config: cfg,
	}

	// 初始化路由
	server.setupRoutes()

	return server
}

// setupRoutes 配置所有路由和中间件
// 这里定义了所有 API 端点
func (s *Server) setupRoutes() {
	// 根据环境设置 Gin 模式
	if s.config.Environment == "prod" {
		gin.SetMode(gin.ReleaseMode)
	} else {
		gin.SetMode(gin.DebugMode)
	}

	// 创建路由引擎
	s.engine = gin.Default()

	// 全局中间件
	s.engine.Use(
		middleware.CORSMiddleware(s.config),
		middleware.LoggingMiddleware(s.logger),
	)

	// 健康检查端点
	s.engine.GET("/health", handlers.HealthCheck)

	// API v1 路由组
	apiV1 := s.engine.Group("/api/v1")

	// 认证相关路由
	authGroup := apiV1.Group("/auth")
	{
		// 用户注册
		authGroup.POST("/register", handlers.NewAuthHandler(s.db, s.logger).Register)
		// 用户登录
		authGroup.POST("/login", handlers.NewAuthHandler(s.db, s.logger).Login)
	}

	// 用户相关路由（需要认证）
	userGroup := apiV1.Group("/users")
	userGroup.Use(middleware.AuthMiddleware(s.config.JWTSecret, s.logger))
	{
		// 获取当前用户信息
		userGroup.GET("/me", handlers.NewUserHandler(s.db, s.logger).GetCurrentUser)
		// 更新当前用户信息
		userGroup.PUT("/me", handlers.NewUserHandler(s.db, s.logger).UpdateProfile)
		// 获取指定用户信息
		userGroup.GET("/:id", handlers.NewUserHandler(s.db, s.logger).GetUser)
	}

	// 帖子相关路由
	postGroup := apiV1.Group("/posts")
	{
		// 获取帖子列表（分页）
		postGroup.GET("", handlers.NewPostHandler(s.db, s.logger).ListPosts)
		// 获取帖子详情
		postGroup.GET("/:postId", handlers.NewPostHandler(s.db, s.logger).GetPost)
	}

	// 需要认证的帖子操作
	postAuthGroup := apiV1.Group("/posts")
	postAuthGroup.Use(middleware.AuthMiddleware(s.config.JWTSecret, s.logger))
	{
		// 创建新帖子
		postAuthGroup.POST("", handlers.NewPostHandler(s.db, s.logger).CreatePost)
		// 更新帖子
		postAuthGroup.PUT("/:postId", handlers.NewPostHandler(s.db, s.logger).UpdatePost)
		// 删除帖子
		postAuthGroup.DELETE("/:postId", handlers.NewPostHandler(s.db, s.logger).DeletePost)
	}

	// 评论相关路由
	commentGroup := apiV1.Group("/posts/:postId/comments")
	{
		// 获取评论列表
		commentGroup.GET("", handlers.NewCommentHandler(s.db, s.logger).ListComments)
	}

	// 需要认证的评论操作
	commentAuthGroup := apiV1.Group("/posts/:postId/comments")
	commentAuthGroup.Use(middleware.AuthMiddleware(s.config.JWTSecret, s.logger))
	{
		// 创建评论
		commentAuthGroup.POST("", handlers.NewCommentHandler(s.db, s.logger).CreateComment)
		// 删除评论
		commentAuthGroup.DELETE("/:commentId", handlers.NewCommentHandler(s.db, s.logger).DeleteComment)
	}
}

// Run 启动 HTTP 服务器
// 参数:
//   - addr: 服务器监听地址（如 ":8080"）
//
// 返回:
//   - error: 错误信息
func (s *Server) Run(addr string) error {
	return s.engine.Run(addr)
}
