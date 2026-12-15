package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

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
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// 1. Database Connection
	dsn := env("DATABASE_URL", "host=localhost user=postgres password=postgres dbname=shortener port=5432 sslmode=disable")
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{TranslateError: true})
	if err != nil {
		return fmt.Errorf("connect to database: %w", err)
	}
	if err := db.AutoMigrate(&domain.URL{}); err != nil {
		return fmt.Errorf("migrate database: %w", err)
	}

	// 2. Redis Connection
	rdb := redis.NewClient(&redis.Options{Addr: env("REDIS_ADDR", "localhost:6379")})
	defer rdb.Close()

	// 3. Dependency Injection
	port := env("PORT", "8080")
	svc := services.NewShortenerService(repository.NewPostgresRepository(db), repository.NewRedisRepository(rdb))
	h := handlers.NewHTTPHandler(svc, env("BASE_URL", "http://localhost:"+port))

	// 4. Echo Setup
	e := echo.New()
	e.HideBanner = true
	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())
	e.Use(middleware.BodyLimit("16K"))

	// Routes
	e.POST("/shorten", h.Shorten)
	e.GET("/stats/:code", h.Stats)
	e.GET("/metrics", echo.WrapHandler(promhttp.Handler()))
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})
	e.GET("/:code", h.Redirect)

	// 5. Start the server and stop it cleanly on Ctrl+C or SIGTERM
	serverErr := make(chan error, 1)
	go func() { serverErr <- e.Start(":" + port) }()

	select {
	case err := <-serverErr:
		return fmt.Errorf("start server: %w", err)
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	err = e.Shutdown(shutdownCtx)
	svc.Wait()
	return err
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
