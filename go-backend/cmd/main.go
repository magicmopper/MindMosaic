package main

import (
	// "github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin"
	"github.com/magicmopper/mindmosaic/internal/api"
	"github.com/magicmopper/mindmosaic/internal/cache"
	"github.com/magicmopper/mindmosaic/internal/config"
	"github.com/magicmopper/mindmosaic/internal/db"
	"github.com/magicmopper/mindmosaic/internal/model"
	"github.com/magicmopper/mindmosaic/internal/redis"
	"github.com/magicmopper/mindmosaic/internal/search"
	"github.com/magicmopper/mindmosaic/internal/service"
	"github.com/magicmopper/mindmosaic/pkg/jwt"
	"github.com/magicmopper/mindmosaic/pkg/logger"
	"go.uber.org/zap"
)

func main() {
	// 获取配置
	cfg, err := config.GetConfig()
	if err != nil {
		panic("加载配置失败: " + err.Error())
	}

	// 启动日志
	logger.InitLogger(cfg.LogLevel, cfg.LogFile, cfg.LogDevelopment)
	logger.Log.Sync()
	logger.Info("---------- MindMasoic starte ----------")

	// 初始化数据库
	defer func() {
		if err := db.CloseDB(); err != nil {
			logger.Error("close db failed", zap.Error(err))
		} else {
			logger.Info("close db")
		}
	}()
	err = db.InitDB()
	if err != nil {
		logger.Fatalf("init db failed: %v", zap.Error(err))
	}
	logger.Info("connect db successed")
	// 这里添加自动迁移
	if err := db.DB.AutoMigrate(&model.Article{}, &model.Category{}, &model.Tag{}, &model.Comment{}); err != nil {
		logger.Fatalf("migrate db failed: %v", zap.Error(err))
	}

	// 启动meilisearch
	err = search.InitSearch()
	if err != nil {
		logger.Warn("init meilisearch failed", zap.Error(err))
	} else {
		logger.Info("connect meilisearch server success")
	}

	// 初始化Redis
	var cacheService cache.Cache
	redisClient, err := redis.NewClient(cfg, logger.Log)
	if err != nil {
		logger.Warn("init redis failed, fallback to memory cache", zap.Error(err))
		cacheService = nil // 使用内存黑名单作为降级
	} else {
		logger.Info("connect redis server success")
		defer func() {
			if err := redisClient.Close(); err != nil {
				logger.Error("close redis failed", zap.Error(err))
			} else {
				logger.Info("close redis")
			}
		}()
		cacheService = cache.NewRedisCache(redisClient.GetClient(), logger.Log)

		// 设置Redis黑名单
		redisBlacklist := jwt.NewRedisTokenBlacklist(cacheService, logger.Log)
		jwt.SetGlobalBlacklist(redisBlacklist)
	}

	// 配置路由

	// 启动http server
	r := gin.New()
	// r.Use()

	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Welcome to MindMosaic Blog API",
			"version": "1.0.0",
		})
	})

	articleService := service.NewArticleService(cacheService)
	articleController := api.NewArticleController(articleService)
	authService := &service.AuthService{}
	authController := api.NewAuthController(authService)

	articleController.RegisterRouters(r)
	authController.RegisterRoutes(r)

	if err := r.Run(":8080"); err != nil {
		logger.Fatal("start MindMosaic failed", zap.Error(err))
	}

}
