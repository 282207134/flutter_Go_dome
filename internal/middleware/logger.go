package middleware

import (
	"fmt"
	"time"
	"gin-study-project/internal/utils"
	"github.com/gin-gonic/gin"
)

// Logger 日志中间件
func Logger() gin.HandlerFunc {
	return gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
		// 自定义日志格式
		logMessage := fmt.Sprintf(
			"[%s] %s %s %d %s %s\n",
			param.TimeStamp.Format("2006-01-02 15:04:05"), // 时间戳
			param.Method,                                   // HTTP方法
			param.Path,                                     // 路径
			param.StatusCode,                               // 状态码
			param.Latency,                                  // 延迟
			param.ClientIP,                                 // 客户端IP
		)
		
		// 如果有错误，记录错误信息
		if param.ErrorMessage != "" {
			logMessage += fmt.Sprintf("Error: %s\n", param.ErrorMessage)
		}
		
		return logMessage
	})
}

// Recovery 恢复中间件 - 处理panic并恢复
func Recovery() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered interface{}) {
		var errorMessage string
		
		// 根据错误类型设置不同的错误信息
		switch err := recovered.(type) {
		case string:
			errorMessage = err
		case error:
			errorMessage = err.Error()
		default:
			errorMessage = "未知错误"
		}
		
		// 记录panic日志
		fmt.Printf("Panic recovered: %s\n", errorMessage)
		fmt.Printf("Request: %s %s\n", c.Request.Method, c.Request.URL.Path)
		fmt.Printf("Client IP: %s\n", c.ClientIP())
		fmt.Printf("User-Agent: %s\n", c.Request.UserAgent())
		
		// 返回错误响应
		utils.ErrorResponse(c, 500, "服务器内部错误", errorMessage)
		c.Abort()
	})
}

// RequestID 请求ID中间件 - 为每个请求生成唯一ID
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 检查是否已有请求ID
		requestID := c.GetHeader("X-Request-ID")
		if requestID == "" {
			// 生成新的请求ID
			requestID = generateRequestID()
		}
		
		// 设置请求ID到上下文
		c.Set("request_id", requestID)
		
		// 设置响应头
		c.Header("X-Request-ID", requestID)
		
		c.Next()
	}
}

// generateRequestID 生成请求ID
func generateRequestID() string {
	// 使用时间戳和随机数生成请求ID
	return fmt.Sprintf("%d", time.Now().UnixNano())
}

// AccessLog 访问日志中间件 - 记录详细的访问信息
func AccessLog() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 记录请求开始时间
		startTime := time.Now()
		
		// 获取请求ID
		requestID, _ := c.Get("request_id")
		
		// 记录请求信息
		fmt.Printf("[%s] 请求开始: %s %s from %s\n",
			requestID,
			c.Request.Method,
			c.Request.URL.Path,
			c.ClientIP(),
		)
		
		// 处理请求
		c.Next()
		
		// 计算处理时间
		latency := time.Since(startTime)
		
		// 记录响应信息
		fmt.Printf("[%s] 请求完成: 状态码 %d, 耗时 %v\n",
			requestID,
			c.Writer.Status(),
			latency,
		)
		
		// 如果响应时间过长，记录警告
		if latency > 5*time.Second {
			fmt.Printf("[%s] 警告: 请求响应时间过长 (%v)\n", requestID, latency)
		}
	}
}

// Performance 性能监控中间件
func Performance() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		
		// 获取内存使用情况（简化版）
		// 在实际项目中可以使用更详细的性能监控
		
		c.Next()
		
		// 计算处理时间
		duration := time.Since(start)
		
		// 记录性能数据
		if duration > 1*time.Second {
			fmt.Printf("Performance Warning: %s %s took %v\n",
				c.Request.Method, c.Request.URL.Path, duration)
		}
	}
}

// Debug 调试中间件
func Debug() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 只在debug模式下启用
		if gin.Mode() != gin.DebugMode {
			c.Next()
			return
		}
		
		// 记录请求详细信息
		fmt.Printf("\n=== Debug Info ===\n")
		fmt.Printf("Method: %s\n", c.Request.Method)
		fmt.Printf("URL: %s\n", c.Request.URL.String())
		fmt.Printf("Headers:\n")
		for key, values := range c.Request.Header {
			fmt.Printf("  %s: %v\n", key, values)
		}
		
		// 如果是POST或PUT请求，记录Body（注意：这会消耗Body）
		if c.Request.Method == "POST" || c.Request.Method == "PUT" {
			body, _ := c.GetRawData()
			fmt.Printf("Body: %s\n", string(body))
			// 需要重新设置Body，以便后续中间件处理
			c.Request.Body = c.Request.Body
		}
		
		fmt.Printf("==================\n\n")
		
		c.Next()
	}
}

// Metrics 指标收集中间件
func Metrics() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		
		c.Next()
		
		// 收集基本指标
		duration := time.Since(start)
		statusCode := c.Writer.Status()
		method := c.Request.Method
		path := c.Request.URL.Path
		
		// 在实际项目中，这里可以将指标发送到监控系统
		fmt.Printf("Metrics: %s %s - Status: %d, Duration: %v\n",
			method, path, statusCode, duration)
		
		// 可以根据状态码分类记录
		switch {
		case statusCode >= 500:
			fmt.Printf("Error Metrics: Server Error - %s %s\n", method, path)
		case statusCode >= 400:
			fmt.Printf("Error Metrics: Client Error - %s %s\n", method, path)
		}
	}
}

// CustomLogger 自定义日志中间件
func CustomLogger(logFile string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 在实际项目中，这里可以将日志写入文件
		// 为了简化示例，这里只输出到控制台
		
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery
		
		// 处理请求
		c.Next()
		
		// 计算延迟
		latency := time.Since(start)
		
		// 获取客户端IP
		clientIP := c.ClientIP()
		
		// 获取状态码
		statusCode := c.Writer.Status()
		
		// 构建完整路径
		if raw != "" {
			path = path + "?" + raw
		}
		
		// 记录日志
		logMessage := fmt.Sprintf(
			"[CUSTOM] %s | %3d | %13v | %15s | %-7s %s",
			time.Now().Format("2006/01/02 - 15:04:05"),
			statusCode,
			latency,
			clientIP,
			c.Request.Method,
			path,
		)
		
		fmt.Println(logMessage)
	}
}