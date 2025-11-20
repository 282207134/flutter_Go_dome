package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// User 用户模型
// 存储用户基本信息
type User struct {
	// 用户唯一标识
	ID string `gorm:"primaryKey" json:"id"`
	// 用户名
	Username string `gorm:"uniqueIndex;not null" json:"username"`
	// 邮箱地址
	Email string `gorm:"uniqueIndex;not null" json:"email"`
	// 密码哈希值
	PasswordHash string `gorm:"not null" json:"-"`
	// 用户昵称
	Nickname string `json:"nickname"`
	// 用户头像 URL
	Avatar string `json:"avatar"`
	// 用户简介
	Bio string `json:"bio"`
	// 账户是否已激活
	IsActive bool `gorm:"default:true" json:"is_active"`
	// 账户创建时间
	CreatedAt time.Time `json:"created_at"`
	// 账户最后更新时间
	UpdatedAt time.Time `json:"updated_at"`
	// 账户删除时间（软删除）
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// 关联的帖子（一对多）
	Posts []Post `json:"posts,omitempty"`
}

// BeforeCreate 在插入数据前生成 UUID
// 这是 GORM 的生命周期钩子
func (u *User) BeforeCreate(tx *gorm.DB) error {
	u.ID = uuid.New().String()
	return nil
}

// Post 帖子模型
// 存储用户发布的内容
type Post struct {
	// 帖子唯一标识
	ID string `gorm:"primaryKey" json:"id"`
	// 发布者用户 ID（外键关联）
	UserID string `gorm:"index;not null" json:"user_id"`
	// 帖子标题
	Title string `gorm:"index;not null" json:"title"`
	// 帖子内容
	Content string `gorm:"type:text;not null" json:"content"`
	// 帖子状态 (draft, published, archived)
	Status string `gorm:"default:'draft'" json:"status"`
	// 点赞数
	LikeCount int `gorm:"default:0" json:"like_count"`
	// 浏览数
	ViewCount int `gorm:"default:0" json:"view_count"`
	// 帖子创建时间
	CreatedAt time.Time `json:"created_at"`
	// 帖子最后更新时间
	UpdatedAt time.Time `json:"updated_at"`
	// 帖子删除时间（软删除）
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// 关联的用户信息（多对一）
	User User `json:"user,omitempty" gorm:"foreignKey:UserID"`
	// 关联的评论列表（一对多）
	Comments []Comment `json:"comments,omitempty"`
}

// BeforeCreate 在插入数据前生成 UUID
func (p *Post) BeforeCreate(tx *gorm.DB) error {
	p.ID = uuid.New().String()
	return nil
}

// Comment 评论模型
// 存储用户对帖子的评论
type Comment struct {
	// 评论唯一标识
	ID string `gorm:"primaryKey" json:"id"`
	// 帖子 ID（外键关联）
	PostID string `gorm:"index;not null" json:"post_id"`
	// 评论者用户 ID（外键关联）
	UserID string `gorm:"index;not null" json:"user_id"`
	// 评论内容
	Content string `gorm:"type:text;not null" json:"content"`
	// 点赞数
	LikeCount int `gorm:"default:0" json:"like_count"`
	// 评论创建时间
	CreatedAt time.Time `json:"created_at"`
	// 评论最后更新时间
	UpdatedAt time.Time `json:"updated_at"`
	// 评论删除时间（软删除）
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// 关联的用户信息（多对一）
	User User `json:"user,omitempty" gorm:"foreignKey:UserID"`
	// 关联的帖子信息（多对一）
	Post Post `json:"post,omitempty" gorm:"foreignKey:PostID"`
}

// BeforeCreate 在插入数据前生成 UUID
func (c *Comment) BeforeCreate(tx *gorm.DB) error {
	c.ID = uuid.New().String()
	return nil
}
