package auth

import (
	"github.com/gin-gonic/gin"

	"microservice/internal/core/config"
	"microservice/internal/core/middleware"
	"microservice/internal/modules/auth/controller"
	"microservice/internal/modules/auth/service"
)

// Module represents the auth module
type Module struct {
	controller *controller.AuthController
	jwtService service.JWTService
}

// NewModule creates a new auth module
func NewModule(cfg *config.Config) *Module {
	// Create LDAP config
	ldapConfig := &service.LDAPConfig{
		Server:   cfg.LDAPServer,
		Port:     cfg.LDAPPort,
		BaseDN:   cfg.LDAPBaseDN,
		UseSSL:   cfg.LDAPUseSSL,
		IDFormat: cfg.LDAPIDFormat,
	}

	// Create services
	ldapService := service.NewLDAPService(ldapConfig)
	jwtService := service.NewJWTService(
		cfg.JWTSecretKey,
		cfg.JWTRefreshKey,
		cfg.JWTAccessExpiry,
		cfg.JWTRefreshExpiry,
	)
	authService := service.NewAuthService(ldapService, jwtService)

	// Create controller
	authController := controller.NewController(authService)

	return &Module{
		controller: authController,
		jwtService: jwtService,
	}
}

// RegisterRoutes registers all routes for this module
func (m *Module) RegisterRoutes(router *gin.RouterGroup) {
	authGroup := router.Group("/auth")
	{
		// Public routes
		authGroup.POST("/login", m.controller.Login)
		authGroup.POST("/refresh", m.controller.RefreshToken)

		// Protected routes
		protected := authGroup.Group("")
		protected.Use(middleware.JWTAuthMiddleware(m.jwtService))
		{
			protected.GET("/profile", m.controller.GetProfile)
			// Add more protected routes as needed
		}
	}
}

// GetJWTService returns the JWT service for use in other modules
func (m *Module) GetJWTService() *service.JWTService {
	return &m.jwtService
}
