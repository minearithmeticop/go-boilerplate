package middleware

import (
	"time"

	"github.com/gin-gonic/gin"

	"microservice/pkg/logger"
)

// Logger middleware logs request information
func Logger(log logger.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		query := c.Request.URL.RawQuery

		c.Next()

		end := time.Now()
		latency := end.Sub(start)

		log.Info(c.Request.Context(),
			"request completed",
			logger.Field{Key: "status", Value: c.Writer.Status()},
			logger.Field{Key: "method", Value: c.Request.Method},
			logger.Field{Key: "path", Value: path},
			logger.Field{Key: "query", Value: query},
			logger.Field{Key: "latency", Value: latency.String()},
			logger.Field{Key: "ip", Value: c.ClientIP()},
			logger.Field{Key: "user-agent", Value: c.Request.UserAgent()},
		)
	}
}
