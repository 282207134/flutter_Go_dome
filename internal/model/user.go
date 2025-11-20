package model

import (
	"time"
)

// User 用户模型
type User struct {
	ID        uint      `json:"id" gorm:"primaryKey"`        // 用户ID
	Username  string    `json:"username" gorm:"unique"`     // 用户名
	Email     string    `json:"email" gorm:"unique"`        // 邮箱
	Password  string    `json:"-" gorm:"not null"`          // 密码（不返回给前端）
	FirstName string    `json:"first_name"`                 // 名
	LastName  string    `json:"last_name"`                  // 姓
	Age       int       `json:"age"`                        // 年龄
	Avatar    string    `json:"avatar"`                     // 头像URL
	Role      string    `json:"role" gorm:"default:user"`    // 角色
	Status    string    `json:"status" gorm:"default:active"` // 状态
	CreatedAt time.Time `json:"created_at"`                 // 创建时间
	UpdatedAt time.Time `json:"updated_at"`                 // 更新时间
}

// UserRegister 用户注册请求结构体
type UserRegister struct {
	Username  string `json:"username" binding:"required,min=3,max=20" example:"johndoe"`     // 用户名
	Email     string `json:"email" binding:"required,email" example:"john@example.com"`      // 邮箱
	Password  string `json:"password" binding:"required,min=6" example:"password123"`        // 密码
	FirstName string `json:"first_name" binding:"required" example:"John"`                   // 名
	LastName  string `json:"last_name" binding:"required" example:"Doe"`                    // 姓
	Age       int    `json:"age" binding:"required,min=1,max=150" example:"25"`             // 年龄
}

// UserLogin 用户登录请求结构体
type UserLogin struct {
	Username string `json:"username" binding:"required" example:"johndoe"`     // 用户名或邮箱
	Password string `json:"password" binding:"required" example:"password123"` // 密码
}

// UserUpdate 用户更新请求结构体
type UserUpdate struct {
	FirstName *string `json:"first_name,omitempty" binding:"omitempty,min=1" example:"John"` // 名
	LastName  *string `json:"last_name,omitempty" binding:"omitempty,min=1" example:"Doe"`  // 姓
	Age       *int    `json:"age,omitempty" binding:"omitempty,min=1,max=150" example:"25"`  // 年龄
	Avatar    *string `json:"avatar,omitempty" example:"https://example.com/avatar.jpg"`     // 头像
}

// UserCreate 管理员创建用户请求结构体
type UserCreate struct {
	Username  string `json:"username" binding:"required,min=3,max=20" example:"newuser"`     // 用户名
	Email     string `json:"email" binding:"required,email" example:"newuser@example.com"`   // 邮箱
	Password  string `json:"password" binding:"required,min=6" example:"password123"`       // 密码
	FirstName string `json:"first_name" binding:"required" example:"New"`                    // 名
	LastName  string `json:"last_name" binding:"required" example:"User"`                   // 姓
	Age       int    `json:"age" binding:"required,min=1,max=150" example:"30"`              // 年龄
	Role      string `json:"role" binding:"required,oneof=user admin" example:"user"`        // 角色
	Status    string `json:"status" binding:"omitempty,oneof=active inactive banned" example:"active"` // 状态
}

// UserResponse 用户响应结构体
type UserResponse struct {
	ID        uint      `json:"id"`        // 用户ID
	Username  string    `json:"username"`  // 用户名
	Email     string    `json:"email"`     // 邮箱
	FirstName string    `json:"first_name"` // 名
	LastName  string    `json:"last_name"`  // 姓
	Age       int       `json:"age"`       // 年龄
	Avatar    string    `json:"avatar"`    // 头像
	Role      string    `json:"role"`      // 角色
	Status    string    `json:"status"`    // 状态
	CreatedAt time.Time `json:"created_at"` // 创建时间
	UpdatedAt time.Time `json:"updated_at"` // 更新时间
}

// LoginResponse 登录响应结构体
type LoginResponse struct {
	Token string       `json:"token"`       // JWT令牌
	User  UserResponse `json:"user"`        // 用户信息
}

// UserListResponse 用户列表响应结构体
type UserListResponse struct {
	Users []UserResponse `json:"users"` // 用户列表
	Total int64           `json:"total"` // 总数
	Page  int             `json:"page"`  // 当前页
	Size  int             `json:"size"`  // 每页数量
}

// TableName 设置表名
func (User) TableName() string {
	return "users"
}

// ToResponse 转换为响应结构体
func (u *User) ToResponse() UserResponse {
	return UserResponse{
		ID:        u.ID,
		Username:  u.Username,
		Email:     u.Email,
		FirstName: u.FirstName,
		LastName:  u.LastName,
		Age:       u.Age,
		Avatar:    u.Avatar,
		Role:      u.Role,
		Status:    u.Status,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
	}
}

// GetFullName 获取全名
func (u *User) GetFullName() string {
	if u.FirstName != "" && u.LastName != "" {
		return u.FirstName + " " + u.LastName
	}
	return u.Username
}

// IsActive 检查用户是否激活
func (u *User) IsActive() bool {
	return u.Status == "active"
}

// IsAdmin 检查用户是否为管理员
func (u *User) IsAdmin() bool {
	return u.Role == "admin"
}