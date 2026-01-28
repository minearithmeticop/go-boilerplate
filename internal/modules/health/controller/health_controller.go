package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"microservice/internal/modules/health/service"
	"microservice/pkg/response"
)

// HealthController handles health check requests
type HealthController struct {
	healthService *service.HealthService
}

// NewController creates a new HealthController
func NewController(healthService *service.HealthService) *HealthController {
	return &HealthController{
		healthService: healthService,
	}
}

// HealthCheck godoc
// @Summary      Show the status of server
// @Description  get the status of server
// @Tags         health
// @Accept       json
// @Produce      json
// @Success      200  {object}  response.Response
// @Router       /health [get]
func (c *HealthController) HealthCheck(ctx *gin.Context) {
	status, err := c.healthService.GetStatus(ctx.Request.Context())
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error(), "SERVER_ERROR")
		return
	}

	response.Success(ctx, http.StatusOK, gin.H{
		"status": status,
	})
}
