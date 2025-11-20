package handlers

import (
	"net/http"

	"github.com/example/flutter-go-hybrid/internal/models"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// UserHandler 用户处理器
type UserHandler struct {
	// 数据库连接
	db *gorm.DB
	// 日志记录器
	logger *zap.Logger
}

// UserResponse 用户响应体结构体
// 返回给客户端的用户信息
type UserResponse struct {
	// 用户 ID
	ID string `json:"id"`
	// 用户名
	Username string `json:"username"`
	// 邮箱
	Email string `json:"email"`
	// 昵称
	Nickname string `json:"nickname"`
	// 头像 URL
	Avatar string `json:"avatar"`
	// 用户简介
	Bio string `json:"bio"`
	// 账户是否激活
	IsActive bool `json:"is_active"`
	// 创建时间
	CreatedAt string `json:"created_at"`
	// 更新时间
	UpdatedAt string `json:"updated_at"`
}

// UpdateProfileRequest 更新用户档案请求体
type UpdateProfileRequest struct {
	// 昵称
	Nickname string `json:"nickname"`
	// 头像 URL
	Avatar string `json:"avatar"`
	// 用户简介
	Bio string `json:"bio"`
}

// NewUserHandler 创建新的用户处理器实例
// 参数:
//   - db: 数据库连接对象
//   - logger: 日志记录器
//
// 返回:
//   - *UserHandler: 新创建的处理器实例
func NewUserHandler(db *gorm.DB, logger *zap.Logger) *UserHandler {
	return &UserHandler{
		db:     db,
		logger: logger,
	}
}

// GetCurrentUser 获取当前用户信息
// 需要认证，从请求上下文中获取用户 ID
// 参数:
//   - c: Gin 上下文
//
// 返回:
//   - 无返回值，通过 c.JSON 返回响应
func (h *UserHandler) GetCurrentUser(c *gin.Context) {
	// 从上下文中获取用户 ID（由 AuthMiddleware 设置）
	userID, exists := c.Get("user_id")
	if !exists {
		h.logger.Warn("上下文中缺少用户 ID")
		c.JSON(http.StatusUnauthorized, gin.H{
			"错误": "未授权",
		})
		return
	}

	// 查询用户信息
	var user models.User
	if err := h.db.First(&user, "id = ?", userID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			h.logger.Warn("用户不存在", zap.String("用户ID", userID.(string)))
			c.JSON(http.StatusNotFound, gin.H{
				"错误": "用户不存在",
			})
			return
		}

		h.logger.Error("查询用户失败", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"错误": "服务器内部错误",
		})
		return
	}

	// 返回用户信息
	c.JSON(http.StatusOK, convertUserToResponse(&user))
}

// GetUser 获取指定用户信息
// 参数:
//   - c: Gin 上下文
//
// 返回:
//   - 无返回值，通过 c.JSON 返回响应
func (h *UserHandler) GetUser(c *gin.Context) {
	userID := c.Param("id")

	// 查询用户信息
	var user models.User
	if err := h.db.First(&user, "id = ?", userID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			h.logger.Warn("用户不存在", zap.String("用户ID", userID))
			c.JSON(http.StatusNotFound, gin.H{
				"错误": "用户不存在",
			})
			return
		}

		h.logger.Error("查询用户失败", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"错误": "服务器内部错误",
		})
		return
	}

	// 返回用户信息
	c.JSON(http.StatusOK, convertUserToResponse(&user))
}

// UpdateProfile 更新当前用户档案信息
// 需要认证，只能更新自己的信息
// 参数:
//   - c: Gin 上下文
//
// 返回:
//   - 无返回值，通过 c.JSON 返回响应
func (h *UserHandler) UpdateProfile(c *gin.Context) {
	// 从上下文中获取用户 ID
	userID, exists := c.Get("user_id")
	if !exists {
		h.logger.Warn("上下文中缺少用户 ID")
		c.JSON(http.StatusUnauthorized, gin.H{
			"错误": "未授权",
		})
		return
	}

	var req UpdateProfileRequest

	// 解析请求体
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warn("请求格式错误", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{
			"错误": "请求格式错误",
		})
		return
	}

	// 更新用户信息
	result := h.db.Model(&models.User{}).Where("id = ?", userID).Updates(map[string]interface{}{
		"nickname": req.Nickname,
		"avatar":   req.Avatar,
		"bio":      req.Bio,
	})

	if result.Error != nil {
		h.logger.Error("更新用户信息失败", zap.Error(result.Error))
		c.JSON(http.StatusInternalServerError, gin.H{
			"错误": "更新用户信息失败",
		})
		return
	}

	// 查询更新后的用户信息
	var user models.User
	h.db.First(&user, "id = ?", userID)

	h.logger.Info("用户信息更新成功", zap.String("用户ID", userID.(string)))

	// 返回更新后的用户信息
	c.JSON(http.StatusOK, convertUserToResponse(&user))
}

// convertUserToResponse 将 User 模型转换为 UserResponse
// 参数:
//   - user: 用户模型
//
// 返回:
//   - *UserResponse: 用户响应体
func convertUserToResponse(user *models.User) *UserResponse {
	return &UserResponse{
		ID:        user.ID,
		Username:  user.Username,
		Email:     user.Email,
		Nickname:  user.Nickname,
		Avatar:    user.Avatar,
		Bio:       user.Bio,
		IsActive:  user.IsActive,
		CreatedAt: user.CreatedAt.String(),
		UpdatedAt: user.UpdatedAt.String(),
	}
}
