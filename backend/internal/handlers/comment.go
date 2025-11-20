package handlers

import (
	"net/http"
	"strconv"

	"github.com/example/flutter-go-hybrid/internal/models"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// CommentHandler 评论处理器
type CommentHandler struct {
	// 数据库连接
	db *gorm.DB
	// 日志记录器
	logger *zap.Logger
}

// CommentResponse 评论响应体结构体
type CommentResponse struct {
	// 评论 ID
	ID string `json:"id"`
	// 帖子 ID
	PostID string `json:"post_id"`
	// 评论者 ID
	UserID string `json:"user_id"`
	// 评论者信息
	User *UserResponse `json:"user,omitempty"`
	// 评论内容
	Content string `json:"content"`
	// 点赞数
	LikeCount int `json:"like_count"`
	// 创建时间
	CreatedAt string `json:"created_at"`
	// 更新时间
	UpdatedAt string `json:"updated_at"`
}

// CreateCommentRequest 创建评论请求体
type CreateCommentRequest struct {
	// 评论内容（必填）
	Content string `json:"content" binding:"required,min=1,max=1000"`
}

// NewCommentHandler 创建新的评论处理器实例
// 参数:
//   - db: 数据库连接对象
//   - logger: 日志记录器
//
// 返回:
//   - *CommentHandler: 新创建的处理器实例
func NewCommentHandler(db *gorm.DB, logger *zap.Logger) *CommentHandler {
	return &CommentHandler{
		db:     db,
		logger: logger,
	}
}

// ListComments 获取评论列表（分页）
// 参数:
//   - c: Gin 上下文
//
// 返回:
//   - 无返回值，通过 c.JSON 返回响应
func (h *CommentHandler) ListComments(c *gin.Context) {
	postID := c.Param("postId")

	// 获取分页参数
	page := 1
	pageSize := 20

	if p := c.Query("page"); p != "" {
		if parsed, err := strconv.Atoi(p); err == nil && parsed > 0 {
			page = parsed
		}
	}

	if ps := c.Query("page_size"); ps != "" {
		if parsed, err := strconv.Atoi(ps); err == nil && parsed > 0 && parsed <= 100 {
			pageSize = parsed
		}
	}

	// 检查帖子是否存在
	var post models.Post
	if err := h.db.First(&post, "id = ?", postID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			h.logger.Warn("帖子不存在", zap.String("帖子ID", postID))
			c.JSON(http.StatusNotFound, gin.H{
				"错误": "帖子不存在",
			})
			return
		}

		h.logger.Error("查询帖子失败", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"错误": "查询失败",
		})
		return
	}

	// 查询评论列表
	var comments []models.Comment
	var total int64

	query := h.db.Where("post_id = ?", postID)

	// 计算总数
	if err := query.Model(&models.Comment{}).Count(&total).Error; err != nil {
		h.logger.Error("查询评论总数失败", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"错误": "查询失败",
		})
		return
	}

	// 分页查询
	offset := (page - 1) * pageSize
	if err := query.Preload("User").Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&comments).Error; err != nil {
		h.logger.Error("查询评论列表失败", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"错误": "查询失败",
		})
		return
	}

	// 转换响应
	var responses []*CommentResponse
	for _, comment := range comments {
		responses = append(responses, convertCommentToResponse(&comment))
	}

	// 计算总页数
	totalPages := int(total) / pageSize
	if int(total)%pageSize > 0 {
		totalPages++
	}

	// 返回分页数据
	c.JSON(http.StatusOK, PaginationResponse{
		Items:      responses,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	})
}

// CreateComment 创建新评论
// 需要认证
// 参数:
//   - c: Gin 上下文
//
// 返回:
//   - 无返回值，通过 c.JSON 返回响应
func (h *CommentHandler) CreateComment(c *gin.Context) {
	// 从上下文中获取用户 ID
	userID, exists := c.Get("user_id")
	if !exists {
		h.logger.Warn("上下文中缺少用户 ID")
		c.JSON(http.StatusUnauthorized, gin.H{
			"错误": "未授权",
		})
		return
	}

	postID := c.Param("postId")

	var req CreateCommentRequest

	// 解析请求体
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warn("创建评论请求格式错误", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{
			"错误": "请求格式错误",
		})
		return
	}

	// 检查帖子是否存在
	var post models.Post
	if err := h.db.First(&post, "id = ?", postID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			h.logger.Warn("帖子不存在", zap.String("帖子ID", postID))
			c.JSON(http.StatusNotFound, gin.H{
				"错误": "帖子不存在",
			})
			return
		}

		h.logger.Error("查询帖子失败", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"错误": "查询失败",
		})
		return
	}

	// 创建评论
	comment := models.Comment{
		PostID:  postID,
		UserID:  userID.(string),
		Content: req.Content,
	}

	if err := h.db.Create(&comment).Error; err != nil {
		h.logger.Error("创建评论失败", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"错误": "创建评论失败",
		})
		return
	}

	h.logger.Info("评论创建成功", zap.String("评论ID", comment.ID), zap.String("帖子ID", postID))

	// 返回创建的评论
	c.JSON(http.StatusCreated, convertCommentToResponse(&comment))
}

// DeleteComment 删除评论
// 需要认证，只能删除自己的评论
// 参数:
//   - c: Gin 上下文
//
// 返回:
//   - 无返回值，通过 c.JSON 返回响应
func (h *CommentHandler) DeleteComment(c *gin.Context) {
	// 从上下文中获取用户 ID
	userID, exists := c.Get("user_id")
	if !exists {
		h.logger.Warn("上下文中缺少用户 ID")
		c.JSON(http.StatusUnauthorized, gin.H{
			"错误": "未授权",
		})
		return
	}

	postID := c.Param("postId")
	commentID := c.Param("commentId")

	// 查询评论
	var comment models.Comment
	if err := h.db.First(&comment, "id = ? AND post_id = ?", commentID, postID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			h.logger.Warn("评论不存在", zap.String("评论ID", commentID))
			c.JSON(http.StatusNotFound, gin.H{
				"错误": "评论不存在",
			})
			return
		}

		h.logger.Error("查询评论失败", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"错误": "查询失败",
		})
		return
	}

	// 检查权限
	if comment.UserID != userID.(string) {
		h.logger.Warn("无权限删除评论", zap.String("用户ID", userID.(string)), zap.String("评论ID", commentID))
		c.JSON(http.StatusForbidden, gin.H{
			"错误": "无权限删除此评论",
		})
		return
	}

	// 删除评论
	if err := h.db.Delete(&comment).Error; err != nil {
		h.logger.Error("删除评论失败", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"错误": "删除评论失败",
		})
		return
	}

	h.logger.Info("评论删除成功", zap.String("评论ID", commentID))

	// 返回成功响应
	c.JSON(http.StatusOK, gin.H{
		"消息": "评论删除成功",
	})
}

// convertCommentToResponse 将 Comment 模型转换为 CommentResponse
// 参数:
//   - comment: 评论模型
//
// 返回:
//   - *CommentResponse: 评论响应体
func convertCommentToResponse(comment *models.Comment) *CommentResponse {
	resp := &CommentResponse{
		ID:        comment.ID,
		PostID:    comment.PostID,
		UserID:    comment.UserID,
		Content:   comment.Content,
		LikeCount: comment.LikeCount,
		CreatedAt: comment.CreatedAt.String(),
		UpdatedAt: comment.UpdatedAt.String(),
	}

	// 如果包含用户信息，转换并添加
	if comment.User.ID != "" {
		resp.User = convertUserToResponse(&comment.User)
	}

	return resp
}
