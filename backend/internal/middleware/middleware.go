package middleware

import (
	"net/http"
	"strings"

	"github.com/example/flutter-go-hybrid/internal/config"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"go.uber.org/zap"
)

// CORSMiddleware CORS 中间件
// 允许跨域请求
func CORSMiddleware(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 设置允许的源
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		// 设置允许的方法
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		// 设置允许的请求头
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		// 设置预检请求缓存时间
		c.Writer.Header().Set("Access-Control-Max-Age", "86400")

		// 处理预检请求
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusOK)
			return
		}

		c.Next()
	}
}

// LoggingMiddleware 日志中间件
// 记录所有 HTTP 请求和响应
func LoggingMiddleware(logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 记录请求信息
		logger.Info(
			"请求",
			zap.String("方法", c.Request.Method),
			zap.String("路径", c.Request.RequestURI),
			zap.String("IP", c.ClientIP()),
		)

		// 处理请求
		c.Next()

		// 记录响应信息
		logger.Info(
			"响应",
			zap.String("方法", c.Request.Method),
			zap.String("路径", c.Request.RequestURI),
			zap.Int("状态码", c.Writer.Status()),
		)
	}
}

// AuthMiddleware 认证中间件
// 验证 JWT token 的有效性
func AuthMiddleware(jwtSecret string, logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 获取 Authorization 请求头
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			logger.Warn("缺少认证 token")
			c.JSON(http.StatusUnauthorized, gin.H{
				"错误": "缺少认证 token",
			})
			c.Abort()
			return
		}

		// 解析 Bearer token
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			logger.Warn("无效的认证头格式")
			c.JSON(http.StatusUnauthorized, gin.H{
				"错误": "无效的认证头格式",
			})
			c.Abort()
			return
		}

		// 验证 token
		token, err := jwt.Parse(parts[1], func(token *jwt.Token) (interface{}, error) {
			return []byte(jwtSecret), nil
		})

		if err != nil || !token.Valid {
			logger.Warn("无效或过期的 token", zap.Error(err))
			c.JSON(http.StatusUnauthorized, gin.H{
				"错误": "无效或过期的 token",
			})
			c.Abort()
			return
		}

		// 从 token 中获取用户 ID
		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			logger.Warn("无法解析 token claims")
			c.JSON(http.StatusUnauthorized, gin.H{
				"错误": "无法解析 token claims",
			})
			c.Abort()
			return
		}

		// 将用户 ID 存储在上下文中
		userID, ok := claims["sub"].(string)
		if !ok {
			logger.Warn("token 中缺少用户 ID")
			c.JSON(http.StatusUnauthorized, gin.H{
				"错误": "token 中缺少用户 ID",
			})
			c.Abort()
			return
		}

		// 设置用户 ID 到上下文
		c.Set("user_id", userID)

		c.Next()
	}
}
