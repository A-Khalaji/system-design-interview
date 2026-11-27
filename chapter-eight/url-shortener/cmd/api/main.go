package main

import (
	"context"
	"log"

	"github.com/gin-gonic/gin"

	"url-shortener/internal/cache"
	"url-shortener/internal/database"
	"url-shortener/internal/model"
	"url-shortener/internal/conversion"

	_ "url-shortener/cmd/api/docs"
)

// @title URL Shortener API
// @version 1.0
// @description URL shortening service using Snowflake, Base62, PostgreSQL and Redis.
// @BasePath /

func main() {
	gin.SetMode(gin.ReleaseMode)

	if err := conversion.InitSnowflake(1); err != nil {
		log.Fatal(err)
	}
	log.Println("Snowflake initialized")

	db, err := database.ConnectPostgres()
	if err != nil {
		log.Fatal(err)
	}
	log.Println("PostgreSQL connected")

	if err := db.AutoMigrate(&model.URL{}); err != nil {
		log.Fatal(err)
	}
	log.Println("Database migration completed")

	redisClient, err := cache.ConnectRedis(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	defer redisClient.Close()
	log.Println("Redis connected")

	router := SetupRouter(db, redisClient)

	log.Println("API listening on :8080")
	if err := router.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}