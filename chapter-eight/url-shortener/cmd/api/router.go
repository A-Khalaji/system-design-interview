package main

import (
	"net/http"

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

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	router.GET("/", func(c *gin.Context) {
		c.File("web/index.html")
	})

	router.POST("/shorten", urlHandler.ShortenURL)
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Short codes are handled as a fallback so they do not conflict with
	// Gin's /swagger/*any wildcard route.
	router.NoRoute(urlHandler.RedirectURL)

	return router
}
