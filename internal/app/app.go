package app

import (
	"context"

	"github.com/gin-gonic/gin"

	"microservice/internal/core/config"
	"microservice/internal/core/database"
	"microservice/internal/core/middleware"
	"microservice/internal/core/server"
	"microservice/internal/modules/auth"
	"microservice/internal/modules/health"
	"microservice/pkg/logger"
)

// ModuleRegistrar is an interface for registering module routes
type ModuleRegistrar interface {
	RegisterRoutes(router *gin.RouterGroup)
}

// App represents the application
type App struct {
	config  *config.Config
	logger  logger.Logger
	server  *server.Server
	db      *database.Database
	modules []ModuleRegistrar
}

// New creates a new application
func New(cfg *config.Config, log logger.Logger, db *database.Database) *App {
	app := &App{
		config: cfg,
		logger: log,
		db:     db,
	}

	// Register modules
	app.registerModules()

	// Initialize server
	router := app.setupRouter()
	app.server = server.New(cfg.ServerAddress, router, log)

	return app
}

// registerModules registers all application modules
func (a *App) registerModules() {
	// Add all modules here
	a.modules = []ModuleRegistrar{
		auth.NewModule(a.config),
		health.NewModule(a.db.DB),
		// Add more modules here
	}
}

// setupRouter sets up the router
func (a *App) setupRouter() *gin.Engine {
	// Set gin mode based on environment
	if a.config.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()

	// Middleware
	r.Use(middleware.Logger(a.logger))
	r.Use(middleware.Recovery(a.logger))

	// API routes
	v1 := r.Group("/api/v1")

	// Register module routes
	for _, module := range a.modules {
		module.RegisterRoutes(v1)
	}

	return r
}

// Start starts the application
func (a *App) Start() error {
	return a.server.Start()
}

// Shutdown gracefully shuts down the application
func (a *App) Shutdown(ctx context.Context) error {
	if err := a.server.Shutdown(ctx); err != nil {
		return err
	}

	if a.db != nil {
		if err := a.db.Close(); err != nil {
			return err
		}
	}

	return nil
}
