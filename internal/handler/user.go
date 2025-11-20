package handler

import (
	"net/http"
	"strconv"
	"gin-study-project/internal/model"
	"gin-study-project/internal/service"
	"gin-study-project/internal/utils"
	"github.com/gin-gonic/gin"
)

// UserHandler 用户处理器结构体
type UserHandler struct {
	userService *service.UserService
}

// NewUserHandler 创建用户处理器
func NewUserHandler() *UserHandler {
	return &UserHandler{
		userService: service.NewUserService(),
	}
}

// Register 用户注册
// @Summary 用户注册
// @Description 创建新用户账户
// @Tags 用户管理
// @Accept json
// @Produce json
// @Param user body model.UserRegister true "用户注册信息"
// @Success 200 {object} utils.Response "注册成功"
// @Failure 400 {object} utils.Response "请求参数错误"
// @Failure 500 {object} utils.Response "服务器内部错误"
// @Router /api/v1/register [post]
func Register(c *gin.Context) {
	var req model.UserRegister
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "请求参数错误", err.Error())
		return
	}
	
	// 验证用户输入
	if err := utils.ValidateStruct(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "数据验证失败", err.Error())
		return
	}
	
	// 调用服务层注册用户
	userService := service.NewUserService()
	user, err := userService.Register(&req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "注册失败", err.Error())
		return
	}
	
	utils.SuccessResponse(c, "注册成功", user)
}

// Login 用户登录
// @Summary 用户登录
// @Description 用户登录获取访问令牌
// @Tags 用户管理
// @Accept json
// @Produce json
// @param login body model.UserLogin true "登录信息"
// @Success 200 {object} utils.Response "登录成功"
// @Failure 400 {object} utils.Response "请求参数错误"
// @Failure 401 {object} utils.Response "认证失败"
// @Router /api/v1/login [post]
func Login(c *gin.Context) {
	var req model.UserLogin
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "请求参数错误", err.Error())
		return
	}
	
	// 验证用户输入
	if err := utils.ValidateStruct(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "数据验证失败", err.Error())
		return
	}
	
	// 调用服务层验证用户
	userService := service.NewUserService()
	token, user, err := userService.Login(&req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusUnauthorized, "登录失败", err.Error())
		return
	}
	
	// 返回登录信息
	loginData := gin.H{
		"token": token,
		"user":  user,
	}
	
	utils.SuccessResponse(c, "登录成功", loginData)
}

// GetUsers 获取用户列表
// @Summary 获取用户列表
// @Description 获取所有用户列表（分页）
// @Tags 用户管理
// @Accept json
// @Produce json
// @Param page query int false "页码" default(1)
// @Param size query int false "每页数量" default(10)
// @Success 200 {object} utils.Response "获取成功"
// @Router /api/v1/users [get]
func GetUsers(c *gin.Context) {
	// 获取分页参数
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))
	
	userService := service.NewUserService()
	users, total, err := userService.GetUsers(page, size)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "获取用户列表失败", err.Error())
		return
	}
	
	// 构建分页响应
	pagination := gin.H{
		"page":  page,
		"size":  size,
		"total": total,
		"data":  users,
	}
	
	utils.SuccessResponse(c, "获取成功", pagination)
}

// GetUserByID 根据ID获取用户
// @Summary 根据ID获取用户
// @Description 通过用户ID获取用户详细信息
// @Tags 用户管理
// @Accept json
// @Produce json
// @Param id path int true "用户ID"
// @Success 200 {object} utils.Response "获取成功"
// @Failure 404 {object} utils.Response "用户不存在"
// @Router /api/v1/users/{id} [get]
func GetUserByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "无效的用户ID", err.Error())
		return
	}
	
	userService := service.NewUserService()
	user, err := userService.GetUserByID(uint(id))
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "用户不存在", err.Error())
		return
	}
	
	utils.SuccessResponse(c, "获取成功", user)
}

// UpdateUser 更新用户信息
// @Summary 更新用户信息
// @Description 更新指定用户的信息
// @Tags 用户管理
// @Accept json
// @Produce json
// @Param id path int true "用户ID"
// @Param user body model.UserUpdate true "用户更新信息"
// @Success 200 {object} utils.Response "更新成功"
// @Failure 400 {object} utils.Response "请求参数错误"
// @Failure 404 {object} utils.Response "用户不存在"
// @Security ApiKeyAuth
// @Router /api/v1/users/{id} [put]
func UpdateUser(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "无效的用户ID", err.Error())
		return
	}
	
	var req model.UserUpdate
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "请求参数错误", err.Error())
		return
	}
	
	// 验证用户输入
	if err := utils.ValidateStruct(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "数据验证失败", err.Error())
		return
	}
	
	userService := service.NewUserService()
	user, err := userService.UpdateUser(uint(id), &req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "更新用户失败", err.Error())
		return
	}
	
	utils.SuccessResponse(c, "更新成功", user)
}

// DeleteUser 删除用户
// @Summary 删除用户
// @Description 删除指定的用户
// @Tags 用户管理
// @Accept json
// @Produce json
// @Param id path int true "用户ID"
// @Success 200 {object} utils.Response "删除成功"
// @Failure 404 {object} utils.Response "用户不存在"
// @Security ApiKeyAuth
// @Router /api/v1/users/{id} [delete]
func DeleteUser(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "无效的用户ID", err.Error())
		return
	}
	
	userService := service.NewUserService()
	err = userService.DeleteUser(uint(id))
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "删除用户失败", err.Error())
		return
	}
	
	utils.SuccessResponse(c, "删除成功", nil)
}

// AdminGetUsers 管理员获取所有用户
// @Summary 管理员获取所有用户
// @Description 管理员获取所有用户信息（无分页限制）
// @Tags 管理员功能
// @Accept json
// @Produce json
// @Success 200 {object} utils.Response "获取成功"
// @Security ApiKeyAuth
// @Router /api/v1/admin/users [get]
func AdminGetUsers(c *gin.Context) {
	userService := service.NewUserService()
	users, err := userService.GetAllUsers()
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "获取用户列表失败", err.Error())
		return
	}
	
	utils.SuccessResponse(c, "获取成功", users)
}

// AdminCreateUser 管理员创建用户
// @Summary 管理员创建用户
// @Description 管理员创建新用户
// @Tags 管理员功能
// @Accept json
// @Produce json
// @Param user body model.UserCreate true "用户创建信息"
// @Success 200 {object} utils.Response "创建成功"
// @Security ApiKeyAuth
// @Router /api/v1/admin/users [post]
func AdminCreateUser(c *gin.Context) {
	var req model.UserCreate
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "请求参数错误", err.Error())
		return
	}
	
	// 验证用户输入
	if err := utils.ValidateStruct(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "数据验证失败", err.Error())
		return
	}
	
	userService := service.NewUserService()
	user, err := userService.CreateUser(&req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "创建用户失败", err.Error())
		return
	}
	
	utils.SuccessResponse(c, "创建成功", user)
}