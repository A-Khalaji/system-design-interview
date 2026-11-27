package main

import (
	"url-shortener/internal/handler"
	"url-shortener/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"gorm.io/gorm"

	_ "url-shortener/cmd/api/docs"
)

func SetupRouter(db *gorm.DB, redisClient *redis.Client) *gin.Engine {
	router := gin.Default()

	urlService := service.NewURLService(db, redisClient)
	urlHandler := handler.NewURLHandler(urlService)

	Routes(router, urlHandler)

	return router
}

func Routes(router *gin.Engine, urlHandler *handler.URLHandler) {
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	router.POST("/shorten", urlHandler.ShortenURL)

	router.GET("/:shortCode", urlHandler.RedirectURL)

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
}
