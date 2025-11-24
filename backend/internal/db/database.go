package db

import (
	"fmt"

	"github.com/example/flutter-go-hybrid/internal/config"
	"github.com/example/flutter-go-hybrid/internal/models"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// InitDB 初始化数据库连接和迁移
// 参数:
//   - cfg: 应用配置对象
//
// 返回:
//   - *gorm.DB: 数据库连接对象
//   - error: 错误信息
func InitDB(cfg *config.Config) (*gorm.DB, error) {
	// 使用 SQLite 数据库
	db, err := gorm.Open(
		sqlite.Open(cfg.DBPath),
		&gorm.Config{
			Logger: logger.Default.LogMode(logger.Info),
		},
	)
	if err != nil {
		return nil, fmt.Errorf("连接数据库失败: %w", err)
	}

	// 执行数据库迁移
	// 这将创建或更新表结构
	if err := db.AutoMigrate(
		&models.User{},
		&models.Post{},
		&models.Comment{},
	); err != nil {
		return nil, fmt.Errorf("执行数据库迁移失败: %w", err)
	}

	return db, nil
}
