package db

import (
	"database/sql"
	"sync"
	"time"

	"github.com/magicmopper/mindmosaic/internal/config"
	"github.com/magicmopper/mindmosaic/internal/model"
	log "github.com/magicmopper/mindmosaic/pkg/logger"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var (
	DB        *gorm.DB
	sqlDB     *sql.DB
	once      sync.Once
	initError error
)

func InitDB() error {
	once.Do(func() {
		cfg, err := config.GetConfig()
		if err != nil {
			log.Infof("Failed to load config: %v", err)
			initError = err
			return
		}

		dsn := cfg.GetDSN()
		gormConfig := &gorm.Config{
			Logger: logger.Default.LogMode(logger.Info),
		}

		DB, err = gorm.Open(mysql.Open(dsn), gormConfig)
		if err != nil {
			initError = err
			return
		}

		// 这里添加自动迁移
		if err := DB.AutoMigrate(&model.Article{}, &model.Category{}, &model.Tag{}, &model.Comment{}); err != nil {
			initError = err
			return
		}

		sqlDB, err = DB.DB()
		if err != nil {
			initError = err
			return
		}

		sqlDB.SetMaxIdleConns(10)
		sqlDB.SetMaxOpenConns(100)
		sqlDB.SetConnMaxLifetime(time.Hour)
	})
	return initError
}

func CloseDB() error {
	log.Info("close db connection")
	if sqlDB != nil {
		return sqlDB.Close()
	}
	return nil
}
