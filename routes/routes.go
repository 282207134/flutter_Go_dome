package routes

import (
	"gin-study-project/internal/handler"
	"gin-study-project/internal/middleware"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// Setup 设置路由
func Setup(r *gin.Engine) {
	// API路由组
	v1 := r.Group("/api/v1")
	{
		// 公开路由（不需要认证）
		public := v1.Group("/")
		{
			// 用户相关路由
			public.POST("/register", handler.Register)      // 用户注册
			public.POST("/login", handler.Login)            // 用户登录
			public.GET("/users", handler.GetUsers)          // 获取用户列表
			public.GET("/users/:id", handler.GetUserByID)    // 根据ID获取用户
			
			// 示例路由
			public.GET("/hello", handler.Hello)              // Hello World示例
			public.GET("/ping", handler.Ping)                // 健康检查
			public.POST("/echo", handler.Echo)               // 回显请求
		}
		
		// 需要认证的路由
		protected := v1.Group("/")
		protected.Use(middleware.AuthMiddleware()) // 使用认证中间件
		{
			// 用户管理路由
			protected.PUT("/users/:id", handler.UpdateUser)     // 更新用户信息
			protected.DELETE("/users/:id", handler.DeleteUser)  // 删除用户
			
			// 管理员路由
			admin := protected.Group("/admin")
			admin.Use(middleware.AdminMiddleware()) // 使用管理员中间件
			{
				admin.GET("/users", handler.AdminGetUsers)     // 管理员获取所有用户
				admin.POST("/users", handler.AdminCreateUser)  // 管理员创建用户
			}
		}
		
		// 文件上传路由
		v1.POST("/upload", handler.UploadFile)        // 单文件上传
		v1.POST("/uploads", handler.UploadFiles)      // 多文件上传
		
		// 中间件演示路由
		v1.GET("/middleware/demo", middleware.DemoMiddleware(), handler.MiddlewareDemo)
	}
	
	// Swagger文档路由
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	
	// 演示路由组
	demo := r.Group("/demo")
	{
		demo.GET("/params/:name", handler.PathParams)    // 路径参数示例
		demo.GET("/query", handler.QueryParams)          // 查询参数示例
		demo.POST("/form", handler.FormData)             // 表单数据示例
		demo.POST("/json", handler.JSONData)             // JSON数据示例
		demo.GET("/header", handler.Headers)             // 请求头示例
		demo.GET("/cookie", handler.Cookies)             // Cookie示例
		demo.GET("/response", handler.ResponseTypes)      // 响应类型示例
		demo.GET("/template", handler.TemplateRender)     // 模板渲染示例
		demo.GET("/redirect", handler.Redirect)           // 重定向示例
		demo.GET("/error", handler.ErrorHandling)        // 错误处理示例
	}
}