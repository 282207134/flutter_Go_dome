package handlers

import (
	"net/http"
	"time"

	"github.com/example/flutter-go-hybrid/internal/models"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// AuthHandler 认证处理器
type AuthHandler struct {
	// 数据库连接
	db *gorm.DB
	// 日志记录器
	logger *zap.Logger
}

// NewAuthHandler 创建新的认证处理器实例
// 参数:
//   - db: 数据库连接对象
//   - logger: 日志记录器
//
// 返回:
//   - *AuthHandler: 新创建的处理器实例
func NewAuthHandler(db *gorm.DB, logger *zap.Logger) *AuthHandler {
	return &AuthHandler{
		db:     db,
		logger: logger,
	}
}

// RegisterRequest 注册请求体结构体
type RegisterRequest struct {
	// 用户名（必填）
	Username string `json:"username" binding:"required,min=3,max=32"`
	// 邮箱地址（必填）
	Email string `json:"email" binding:"required,email"`
	// 密码（必填）
	Password string `json:"password" binding:"required,min=6,max=128"`
	// 昵称（可选）
	Nickname string `json:"nickname"`
}

// LoginRequest 登录请求体结构体
type LoginRequest struct {
	// 用户名或邮箱（必填）
	Username string `json:"username" binding:"required"`
	// 密码（必填）
	Password string `json:"password" binding:"required"`
}

// AuthResponse 认证响应体结构体
// 包含用户信息和 JWT token
type AuthResponse struct {
	// JWT 访问令牌
	Token string `json:"token"`
	// 用户信息
	User *UserResponse `json:"user"`
}

// Register 处理用户注册请求
// 参数:
//   - c: Gin 上下文
//
// 返回:
//   - 无返回值，通过 c.JSON 返回响应
func (h *AuthHandler) Register(c *gin.Context) {
	var req RegisterRequest

	// 解析请求体
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warn("注册请求格式错误", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{
			"错误": "请求格式错误",
			"详情": err.Error(),
		})
		return
	}

	// 检查用户是否已存在
	var existingUser models.User
	if result := h.db.Where("username = ? OR email = ?", req.Username, req.Email).First(&existingUser); result.Error == nil {
		h.logger.Warn("用户已存在", zap.String("用户名", req.Username))
		c.JSON(http.StatusConflict, gin.H{
			"错误": "用户名或邮箱已被注册",
		})
		return
	}

	// 加密密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		h.logger.Error("密码加密失败", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"错误": "服务器内部错误",
		})
		return
	}

	// 创建新用户
	user := models.User{
		Username:     req.Username,
		Email:        req.Email,
		PasswordHash: string(hashedPassword),
		Nickname:     req.Nickname,
		IsActive:     true,
	}

	// 保存用户到数据库
	if err := h.db.Create(&user).Error; err != nil {
		h.logger.Error("创建用户失败", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"错误": "创建用户失败",
		})
		return
	}

	h.logger.Info("用户注册成功", zap.String("用户名", user.Username))

	// 生成 JWT token
	token, err := h.generateToken(user.ID)
	if err != nil {
		h.logger.Error("生成 token 失败", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"错误": "服务器内部错误",
		})
		return
	}

	// 返回响应
	c.JSON(http.StatusCreated, AuthResponse{
		Token: token,
		User:  convertUserToResponse(&user),
	})
}

// Login 处理用户登录请求
// 参数:
//   - c: Gin 上下文
//
// 返回:
//   - 无返回值，通过 c.JSON 返回响应
func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest

	// 解析请求体
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warn("登录请求格式错误", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{
			"错误": "请求格式错误",
		})
		return
	}

	// 查询用户
	var user models.User
	result := h.db.Where("username = ? OR email = ?", req.Username, req.Username).First(&user)
	if result.Error != nil {
		h.logger.Warn("用户不存在", zap.String("用户名", req.Username))
		c.JSON(http.StatusUnauthorized, gin.H{
			"错误": "用户名或密码错误",
		})
		return
	}

	// 验证密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		h.logger.Warn("密码错误", zap.String("用户名", req.Username))
		c.JSON(http.StatusUnauthorized, gin.H{
			"错误": "用户名或密码错误",
		})
		return
	}

	// 检查账户是否激活
	if !user.IsActive {
		h.logger.Warn("账户未激活", zap.String("用户ID", user.ID))
		c.JSON(http.StatusForbidden, gin.H{
			"错误": "账户未激活",
		})
		return
	}

	h.logger.Info("用户登录成功", zap.String("用户名", user.Username))

	// 生成 JWT token
	token, err := h.generateToken(user.ID)
	if err != nil {
		h.logger.Error("生成 token 失败", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"错误": "服务器内部错误",
		})
		return
	}

	// 返回响应
	c.JSON(http.StatusOK, AuthResponse{
		Token: token,
		User:  convertUserToResponse(&user),
	})
}

// generateToken 生成 JWT token
// 参数:
//   - userID: 用户 ID
//
// 返回:
//   - string: JWT token 字符串
//   - error: 错误信息
func (h *AuthHandler) generateToken(userID string) (string, error) {
	// 创建 JWT claims
	claims := jwt.MapClaims{
		// 用户 ID 作为主体
		"sub": userID,
		// token 过期时间为 24 小时后
		"exp": time.Now().Add(24 * time.Hour).Unix(),
		// token 签发时间为现在
		"iat": time.Now().Unix(),
	}

	// 创建 token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// 使用密钥签署 token
	// 注意：实际应用中应该从配置中读取密钥
	tokenString, err := token.SignedString([]byte("your-secret-key-change-in-production"))
	if err != nil {
		return "", err
	}

	return tokenString, nil
}
