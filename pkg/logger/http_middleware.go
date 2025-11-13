package logger

import (
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func HTTPMiddleware(c *gin.Context) {
	Info("Request started",
		zap.String("method", c.Request.Method),
		zap.String("path", c.Request.URL.Path),
	)

	startTime := time.Now()

	c.Next()

	duration := time.Since(startTime)
	status := c.Writer.Status()

	if status >= 400 {
		Error("Request failed",
			zap.String("method", c.Request.Method),
			zap.String("path", c.Request.URL.Path),
			zap.Int("status", status),
			zap.Duration("duration", duration),
		)
	} else {
		Info("Request completed",
			zap.String("method", c.Request.Method),
			zap.String("path", c.Request.URL.Path),
			zap.Int("status", status),
			zap.Duration("duration", duration),
		)
	}
}
