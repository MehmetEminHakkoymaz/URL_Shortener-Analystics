package main

import (
	"log"
	"net/http"
	"os"

	"url-shortener/internal/adapters/handlers"
	"url-shortener/internal/adapters/repository"
	"url-shortener/internal/core/domain"
	"url-shortener/internal/core/services"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/redis/go-redis/v9"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	// 1. Database Connection
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "host=localhost user=postgres password=postgres dbname=shortener port=5432 sslmode=disable"
	}
	//a
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database: ", err)
	}

	// Auto Migrate
	db.AutoMigrate(&domain.URL{})

	// 2. Redis Connection
	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "localhost:6379"
	}
	rdb := redis.NewClient(&redis.Options{
		Addr: redisAddr,
	})

	// 3. Dependency Injection
	urlRepo := repository.NewPostgresRepository(db)
	cacheRepo := repository.NewRedisRepository(rdb)
	svc := services.NewShortenerService(urlRepo, cacheRepo)
	h := handlers.NewHTTPHandler(svc)

	// 4. Echo Setup
	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	// Routes
	e.POST("/shorten", h.Shorten)
	e.GET("/:code", h.Redirect)
	
	// Metrics
	e.GET("/metrics", echo.WrapHandler(promhttp.Handler()))

	// Health Check
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})

	// Start Server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	e.Logger.Fatal(e.Start(":" + port))
}
