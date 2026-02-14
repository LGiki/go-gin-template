package middleware

import (
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
)

func LoggerMiddleware(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery

		// Process request
		c.Next()

		end := time.Now()
		latency := end.Sub(start)

		clientIP := c.ClientIP()
		method := c.Request.Method
		statusCode := c.Writer.Status()
		errorMessage := c.Errors.ByType(gin.ErrorTypePrivate).String()

		attributes := []slog.Attr{
			slog.String("method", method),
			slog.Int("status", statusCode),
			slog.String("path", path),
			slog.String("ip", clientIP),
			slog.Duration("latency", latency),
		}

		if raw != "" {
			attributes = append(attributes, slog.String("query", raw))
		}
		if errorMessage != "" {
			attributes = append(attributes, slog.String("error", errorMessage))
		}

		if statusCode >= 500 {
			logger.LogAttrs(c.Request.Context(), slog.LevelError, "Request failed", attributes...)
		} else {
			logger.LogAttrs(c.Request.Context(), slog.LevelInfo, "Request processed", attributes...)
		}
	}
}
