package middleware

import (
	"net/http"
	"runtime/debug"

	"github.com/gin-gonic/gin"

	"microservice/pkg/logger"
	"microservice/pkg/response"
)

// Recovery middleware recovers from any panics and writes a 500 if there was one
func Recovery(log logger.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				log.Error(c.Request.Context(),
					"panic recovered",
					logger.Field{Key: "error", Value: err},
					logger.Field{Key: "stack", Value: string(debug.Stack())},
				)

				response.Error(c, http.StatusInternalServerError, "Internal Server Error", "INTERNAL_ERROR")
				c.Abort()
			}
		}()
		c.Next()
	}
}
