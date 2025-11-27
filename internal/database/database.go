package database

import (
	"fmt"
	"log"

	"github.com/zhangkai/dlkit-v2/config"
	"github.com/zhangkai/dlkit-v2/internal/models"
	"gorm.io/driver/mysql"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// DB 全局数据库实例
var DB *gorm.DB

// InitDB 初始化数据库连接
func InitDB() error {
	var err error
	var dialector gorm.Dialector

	cfg := config.GlobalConfig.Database

	// 根据配置选择数据库类型
	switch cfg.Type {
	case "mysql":
		dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
			cfg.User,
			cfg.Password,
			cfg.Host,
			cfg.Port,
			cfg.DBName,
		)
		dialector = mysql.Open(dsn)
		log.Printf("使用MySQL数据库: %s:%d/%s", cfg.Host, cfg.Port, cfg.DBName)

	case "sqlite":
		dialector = sqlite.Open(cfg.FilePath)
		log.Printf("使用SQLite数据库: %s", cfg.FilePath)

	default:
		return fmt.Errorf("不支持的数据库类型: %s", cfg.Type)
	}

	// 配置GORM
	gormConfig := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	}

	// 创建数据库连接
	DB, err = gorm.Open(dialector, gormConfig)
	if err != nil {
		return fmt.Errorf("连接数据库失败: %v", err)
	}

	log.Println("数据库连接成功")

	// 自动迁移表结构
	if err := autoMigrate(); err != nil {
		return fmt.Errorf("数据库迁移失败: %v", err)
	}

	log.Println("数据库表结构迁移完成")

	return nil
}

// autoMigrate 自动迁移所有表结构
func autoMigrate() error {
	return DB.AutoMigrate(
		&models.Scope{},
		&models.Group{},
		&models.Volume{},
		&models.Workstation{},
		&models.PNP{},
		&models.OperationLog{},
	)
}

// Close 关闭数据库连接
func Close() error {
	sqlDB, err := DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}
