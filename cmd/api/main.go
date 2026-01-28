package main

import (
	"context"

	"os"
	"os/signal"
	"syscall"
	"time"

	"microservice/internal/app"
	"microservice/internal/core/config"
	"microservice/internal/core/database"
	"microservice/pkg/logger"
)

// @title           Microservice API
// @version         1.0
// @description     A microservice API
// @BasePath        /api/v1
func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		panic("failed to load configuration: " + err.Error())
	}

	// Initialize logger
	log, err := logger.New(logger.Config{
		Level:  cfg.LogLevel,
		Format: cfg.LogFormat,
	})
	if err != nil {
		panic("failed to initialize logger: " + err.Error())
	}

	ctx := context.Background()
	log.Info(ctx, "starting application", logger.Field{Key: "env", Value: cfg.Environment})

	// Initialize database
	db, err := database.New(cfg)
	if err != nil {
		log.Error(ctx, "failed to initialize database", logger.Field{Key: "error", Value: err.Error()})
		panic("failed to initialize database: " + err.Error())
	}

	// Ping database to check connection
	if err := db.Ping(ctx); err != nil {
		log.Error(ctx, "failed to ping database", logger.Field{Key: "error", Value: err.Error()})
		panic("failed to ping database: " + err.Error())
	}

	log.Info(ctx, "connected to database successfully")

	// Initialize application
	application := app.New(cfg, log, db)

	// Start server in a goroutine
	go func() {
		if err := application.Start(); err != nil {
			log.Error(ctx, "server error", logger.Field{Key: "error", Value: err.Error()})
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info(ctx, "shutting down server")

	shutdownCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := application.Shutdown(shutdownCtx); err != nil {
		log.Error(ctx, "server shutdown error", logger.Field{Key: "error", Value: err.Error()})
	}

	log.Info(ctx, "server stopped")
}
