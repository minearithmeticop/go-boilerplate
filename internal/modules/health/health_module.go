package health

import (
	"github.com/gin-gonic/gin"

	"github.com/jmoiron/sqlx"

	"microservice/internal/modules/health/controller"
	"microservice/internal/modules/health/service"
)

// Module represents the health module
type Module struct {
	controller *controller.HealthController
}

// NewModule creates a new health module
func NewModule(db *sqlx.DB) *Module {
	healthService := service.NewHealthService(db)
	healthController := controller.NewController(healthService)

	return &Module{
		controller: healthController,
	}
}

// RegisterRoutes registers all routes for this module
func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	router.GET("/health", m.controller.HealthCheck)
}
