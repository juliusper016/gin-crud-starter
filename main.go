package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"gin-crud-starter/internal/cache"
	"gin-crud-starter/internal/config"
	"gin-crud-starter/internal/database"
	"gin-crud-starter/internal/product/handler"
	"gin-crud-starter/internal/product/repository"
	"gin-crud-starter/internal/product/service"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	// Connect to PostgreSQL through GORM.
	if err := database.RunMigrations(cfg); err != nil {
		log.Fatalf("run database migrations: %v", err)
	}

	db, err := database.ConnectPostgres(cfg)
	if err != nil {
		log.Fatalf("connect PostgreSQL: %v", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("get PostgreSQL connection pool: %v", err)
	}
	defer sqlDB.Close()

	// For this starter, GORM creates the products table from the model.
	// if err := db.AutoMigrate(&product.Product{}); err != nil {
	// 	log.Fatalf("migrate database: %v", err)
	// }

	startupCtx, cancelStartup := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancelStartup()

	redisClient, err := cache.ConnectRedis(startupCtx, cfg)
	if err != nil {
		log.Fatalf("connect Redis: %v", err)
	}
	defer redisClient.Close()

	if cfg.AppEnv != "development" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())

	router.GET("/health", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()

		checks := gin.H{
			"postgres": "ok",
			"redis":    "ok",
		}
		statusCode := http.StatusOK

		if err := sqlDB.PingContext(ctx); err != nil {
			checks["postgres"] = "unavailable"
			statusCode = http.StatusServiceUnavailable
		}

		if err := redisClient.Ping(ctx).Err(); err != nil {
			checks["redis"] = "unavailable"
			statusCode = http.StatusServiceUnavailable
		}

		status := "ok"
		if statusCode != http.StatusOK {
			status = "degraded"
		}

		c.JSON(statusCode, gin.H{
			"status": status,
			"checks": checks,
		})
	})

	productRepository := repository.New(db)
	productService := service.New(
		productRepository,
		redisClient,
		cfg.RedisCacheTTL,
	)
	productHandler := handler.New(productService)
	productHandler.RegisterRoutes(router)

	server := &http.Server{
		Addr:              ":" + cfg.AppPort,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	serverErrors := make(chan error, 1)
	go func() {
		log.Printf("API listening on port %s", cfg.AppPort)
		serverErrors <- server.ListenAndServe()
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(stop)

	select {
	case signal := <-stop:
		log.Printf("received shutdown signal: %s", signal)
	case err := <-serverErrors:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("HTTP server error: %v", err)
		}
	}

	shutdownCtx, cancelShutdown := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancelShutdown()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("server shutdown error: %v", err)
	}
}
