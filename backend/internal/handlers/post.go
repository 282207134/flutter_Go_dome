package handlers

import (
	"net/http"
	"strconv"

	"github.com/example/flutter-go-hybrid/internal/models"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// PostHandler 帖子处理器
type PostHandler struct {
	// 数据库连接
	db *gorm.DB
	// 日志记录器
	logger *zap.Logger
}

// PostResponse 帖子响应体结构体
type PostResponse struct {
	// 帖子 ID
	ID string `json:"id"`
	// 发布者 ID
	UserID string `json:"user_id"`
	// 发布者信息
	User *UserResponse `json:"user,omitempty"`
	// 帖子标题
	Title string `json:"title"`
	// 帖子内容
	Content string `json:"content"`
	// 帖子状态
	Status string `json:"status"`
	// 点赞数
	LikeCount int `json:"like_count"`
	// 浏览数
	ViewCount int `json:"view_count"`
	// 创建时间
	CreatedAt string `json:"created_at"`
	// 更新时间
	UpdatedAt string `json:"updated_at"`
}

// CreatePostRequest 创建帖子请求体
type CreatePostRequest struct {
	// 帖子标题（必填）
	Title string `json:"title" binding:"required,min=1,max=200"`
	// 帖子内容（必填）
	Content string `json:"content" binding:"required,min=1,max=10000"`
	// 帖子状态，默认为 draft
	Status string `json:"status"`
}

// UpdatePostRequest 更新帖子请求体
type UpdatePostRequest struct {
	// 帖子标题
	Title string `json:"title"`
	// 帖子内容
	Content string `json:"content"`
	// 帖子状态
	Status string `json:"status"`
}

// PaginationResponse 分页响应体
// 包含分页信息和数据列表
type PaginationResponse struct {
	// 数据项列表
	Items interface{} `json:"items"`
	// 总数
	Total int64 `json:"total"`
	// 当前页码
	Page int `json:"page"`
	// 每页数量
	PageSize int `json:"page_size"`
	// 总页数
	TotalPages int `json:"total_pages"`
}

// NewPostHandler 创建新的帖子处理器实例
// 参数:
//   - db: 数据库连接对象
//   - logger: 日志记录器
//
// 返回:
//   - *PostHandler: 新创建的处理器实例
func NewPostHandler(db *gorm.DB, logger *zap.Logger) *PostHandler {
	return &PostHandler{
		db:     db,
		logger: logger,
	}
}

// ListPosts 获取帖子列表（分页）
// 支持分页、排序等参数
// 参数:
//   - c: Gin 上下文
//
// 返回:
//   - 无返回值，通过 c.JSON 返回响应
func (h *PostHandler) ListPosts(c *gin.Context) {
	// 获取分页参数
	page := 1
	pageSize := 10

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

	// 查询帖子列表
	var posts []models.Post
	var total int64

	query := h.db.Where("status = ?", "published")

	// 计算总数
	if err := query.Model(&models.Post{}).Count(&total).Error; err != nil {
		h.logger.Error("查询帖子总数失败", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"错误": "查询失败",
		})
		return
	}

	// 分页查询
	offset := (page - 1) * pageSize
	if err := query.Preload("User").Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&posts).Error; err != nil {
		h.logger.Error("查询帖子列表失败", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"错误": "查询失败",
		})
		return
	}

	// 转换响应
	var responses []*PostResponse
	for _, post := range posts {
		responses = append(responses, convertPostToResponse(&post))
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

// GetPost 获取帖子详情
// 参数:
//   - c: Gin 上下文
//
// 返回:
//   - 无返回值，通过 c.JSON 返回响应
func (h *PostHandler) GetPost(c *gin.Context) {
	postID := c.Param("id")

	// 查询帖子
	var post models.Post
	if err := h.db.Preload("User").Preload("Comments").First(&post, "id = ?", postID).Error; err != nil {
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

	// 增加浏览数
	h.db.Model(&post).Update("view_count", gorm.Expr("view_count + ?", 1))

	// 返回帖子信息
	c.JSON(http.StatusOK, convertPostToResponse(&post))
}

// CreatePost 创建新帖子
// 需要认证
// 参数:
//   - c: Gin 上下文
//
// 返回:
//   - 无返回值，通过 c.JSON 返回响应
func (h *PostHandler) CreatePost(c *gin.Context) {
	// 从上下文中获取用户 ID
	userID, exists := c.Get("user_id")
	if !exists {
		h.logger.Warn("上下文中缺少用户 ID")
		c.JSON(http.StatusUnauthorized, gin.H{
			"错误": "未授权",
		})
		return
	}

	var req CreatePostRequest

	// 解析请求体
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warn("创建帖子请求格式错误", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{
			"错误": "请求格式错误",
		})
		return
	}

	// 设置默认状态
	if req.Status == "" {
		req.Status = "draft"
	}

	// 创建帖子
	post := models.Post{
		UserID:  userID.(string),
		Title:   req.Title,
		Content: req.Content,
		Status:  req.Status,
	}

	if err := h.db.Create(&post).Error; err != nil {
		h.logger.Error("创建帖子失败", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"错误": "创建帖子失败",
		})
		return
	}

	h.logger.Info("帖子创建成功", zap.String("帖子ID", post.ID), zap.String("用户ID", userID.(string)))

	// 返回创建的帖子
	c.JSON(http.StatusCreated, convertPostToResponse(&post))
}

// UpdatePost 更新帖子
// 需要认证，只能更新自己的帖子
// 参数:
//   - c: Gin 上下文
//
// 返回:
//   - 无返回值，通过 c.JSON 返回响应
func (h *PostHandler) UpdatePost(c *gin.Context) {
	// 从上下文中获取用户 ID
	userID, exists := c.Get("user_id")
	if !exists {
		h.logger.Warn("上下文中缺少用户 ID")
		c.JSON(http.StatusUnauthorized, gin.H{
			"错误": "未授权",
		})
		return
	}

	postID := c.Param("id")

	var req UpdatePostRequest

	// 解析请求体
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Warn("更新帖子请求格式错误", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{
			"错误": "请求格式错误",
		})
		return
	}

	// 查询帖子
	var post models.Post
	if err := h.db.First(&post, "id = ?", postID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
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

	// 检查权限
	if post.UserID != userID.(string) {
		h.logger.Warn("无权限更新帖子", zap.String("用户ID", userID.(string)), zap.String("帖子ID", postID))
		c.JSON(http.StatusForbidden, gin.H{
			"错误": "无权限更新此帖子",
		})
		return
	}

	// 更新帖子
	updateData := map[string]interface{}{}
	if req.Title != "" {
		updateData["title"] = req.Title
	}
	if req.Content != "" {
		updateData["content"] = req.Content
	}
	if req.Status != "" {
		updateData["status"] = req.Status
	}

	if err := h.db.Model(&post).Updates(updateData).Error; err != nil {
		h.logger.Error("更新帖子失败", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"错误": "更新帖子失败",
		})
		return
	}

	h.logger.Info("帖子更新成功", zap.String("帖子ID", postID))

	// 返回更新后的帖子
	c.JSON(http.StatusOK, convertPostToResponse(&post))
}

// DeletePost 删除帖子
// 需要认证，只能删除自己的帖子
// 参数:
//   - c: Gin 上下文
//
// 返回:
//   - 无返回值，通过 c.JSON 返回响应
func (h *PostHandler) DeletePost(c *gin.Context) {
	// 从上下文中获取用户 ID
	userID, exists := c.Get("user_id")
	if !exists {
		h.logger.Warn("上下文中缺少用户 ID")
		c.JSON(http.StatusUnauthorized, gin.H{
			"错误": "未授权",
		})
		return
	}

	postID := c.Param("id")

	// 查询帖子
	var post models.Post
	if err := h.db.First(&post, "id = ?", postID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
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

	// 检查权限
	if post.UserID != userID.(string) {
		h.logger.Warn("无权限删除帖子", zap.String("用户ID", userID.(string)), zap.String("帖子ID", postID))
		c.JSON(http.StatusForbidden, gin.H{
			"错误": "无权限删除此帖子",
		})
		return
	}

	// 删除帖子
	if err := h.db.Delete(&post).Error; err != nil {
		h.logger.Error("删除帖子失败", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"错误": "删除帖子失败",
		})
		return
	}

	h.logger.Info("帖子删除成功", zap.String("帖子ID", postID))

	// 返回成功响应
	c.JSON(http.StatusOK, gin.H{
		"消息": "帖子删除成功",
	})
}

// convertPostToResponse 将 Post 模型转换为 PostResponse
// 参数:
//   - post: 帖子模型
//
// 返回:
//   - *PostResponse: 帖子响应体
func convertPostToResponse(post *models.Post) *PostResponse {
	resp := &PostResponse{
		ID:        post.ID,
		UserID:    post.UserID,
		Title:     post.Title,
		Content:   post.Content,
		Status:    post.Status,
		LikeCount: post.LikeCount,
		ViewCount: post.ViewCount,
		CreatedAt: post.CreatedAt.String(),
		UpdatedAt: post.UpdatedAt.String(),
	}

	// 如果包含用户信息，转换并添加
	if post.User.ID != "" {
		resp.User = convertUserToResponse(&post.User)
	}

	return resp
}
