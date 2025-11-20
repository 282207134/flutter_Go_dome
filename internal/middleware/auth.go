package middleware

import (
	"fmt"
	"net/http"
	"strings"
	"time"
	"gin-study-project/internal/utils"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// AuthMiddleware JWT认证中间件
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 获取Authorization头
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			utils.ErrorResponse(c, http.StatusUnauthorized, "认证失败", "缺少Authorization头")
			c.Abort()
			return
		}
		
		// 检查Bearer前缀
		parts := strings.SplitN(authHeader, " ", 2)
		if !(len(parts) == 2 && parts[0] == "Bearer") {
			utils.ErrorResponse(c, http.StatusUnauthorized, "认证失败", "Authorization格式错误")
			c.Abort()
			return
		}
		
		// 解析JWT令牌
		token, err := jwt.Parse(parts[1], func(token *jwt.Token) (interface{}, error) {
			// 验证签名算法
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return []byte("your-secret-key"), nil // 这里应该从配置中获取
		})
		
		if err != nil || !token.Valid {
			utils.ErrorResponse(c, http.StatusUnauthorized, "认证失败", "无效的令牌")
			c.Abort()
			return
		}
		
		// 提取用户信息
		if claims, ok := token.Claims.(jwt.MapClaims); ok {
			c.Set("user_id", claims["user_id"])
			c.Set("username", claims["username"])
			c.Set("role", claims["role"])
		}
		
		c.Next()
	}
}

// AdminMiddleware 管理员权限中间件
func AdminMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 检查用户角色
		role, exists := c.Get("role")
		if !exists {
			utils.ErrorResponse(c, http.StatusForbidden, "权限不足", "无法获取用户角色")
			c.Abort()
			return
		}
		
		if role != "admin" {
			utils.ErrorResponse(c, http.StatusForbidden, "权限不足", "需要管理员权限")
			c.Abort()
			return
		}
		
		c.Next()
	}
}

// RateLimit 限流中间件
func RateLimit() gin.HandlerFunc {
	// 这里可以实现基于令牌桶或滑动窗口的限流算法
	// 为了简化示例，这里只是一个占位符
	return func(c *gin.Context) {
		c.Next()
	}
}

// RequestSizeLimit 请求大小限制中间件
func RequestSizeLimit(maxSize int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.ContentLength > maxSize {
			utils.ErrorResponse(c, http.StatusRequestEntityTooLarge, "请求实体过大", 
				fmt.Sprintf("请求大小超过限制，最大允许 %d 字节", maxSize))
			c.Abort()
			return
		}
		c.Next()
	}
}

// Timeout 请求超时中间件
func Timeout(timeout time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 设置请求超时
		c.Request = c.Request.WithContext(c.Request.Context())
		
		// 使用channel来实现超时控制
		finish := make(chan struct{})
		go func() {
			c.Next()
			finish <- struct{}{}
		}()
		
		select {
		case <-finish:
			return
		case <-time.After(timeout):
			utils.ErrorResponse(c, http.StatusRequestTimeout, "请求超时", 
				fmt.Sprintf("请求处理时间超过 %v", timeout))
			c.Abort()
			return
		}
	}
}

// DemoMiddleware 演示中间件
func DemoMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 在请求处理前设置数据
		c.Set("demo_data", "这是由中间件设置的数据")
		
		// 记录请求开始时间
		start := time.Now()
		
		// 处理请求
		c.Next()
		
		// 计算处理时间
		latency := time.Since(start)
		
		// 设置响应头
		c.Header("X-Response-Time", latency.String())
		c.Header("X-Demo-Middleware", "processed")
		
		// 记录日志
		fmt.Printf("请求处理完成: %s %s - 耗时: %v\n", 
			c.Request.Method, c.Request.URL.Path, latency)
	}
}

// SecurityHeaders 安全头中间件
func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 设置安全相关的HTTP头
		c.Header("X-Frame-Options", "DENY")
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-XSS-Protection", "1; mode=block")
		c.Header("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		c.Header("Content-Security-Policy", "default-src 'self'")
		
		c.Next()
	}
}

// ApiVersion API版本中间件
func ApiVersion() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 从URL路径或请求头中获取API版本
		version := c.Param("version")
		if version == "" {
			version = c.GetHeader("API-Version")
		}
		if version == "" {
			version = "v1" // 默认版本
		}
		
		// 设置版本到上下文
		c.Set("api_version", version)
		
		// 设置响应头
		c.Header("API-Version", version)
		
		c.Next()
	}
}

// Maintenance 维护模式中间件
func Maintenance(enable bool, message string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !enable {
			c.Next()
			return
		}
		
		// 检查是否是管理员IP（这里简化处理）
		adminIP := "127.0.0.1" // 应该从配置中读取
		if c.ClientIP() == adminIP {
			c.Next()
			return
		}
		
		// 返回维护模式响应
		c.JSON(503, gin.H{
			"code":    503,
			"message": "系统维护中",
			"data":    message,
		})
		c.Abort()
	}
}