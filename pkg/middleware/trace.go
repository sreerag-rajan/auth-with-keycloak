package middleware

import (
	"auth-service/pkg/logger"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

const TraceIDKey = "TraceID"
const XTraceIDHeader = "X-Trace-ID"

func RequestTrace() gin.HandlerFunc {
	return func(c *gin.Context) {
		traceID := c.GetHeader(XTraceIDHeader)
		if traceID == "" {
			traceID = uuid.New().String()
		}

		// Set in context
		c.Set(TraceIDKey, traceID)

		// Set in response header
		c.Writer.Header().Set(XTraceIDHeader, traceID)

		c.Next()
	}
}

func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery

		c.Next()

		end := time.Now()
		latency := end.Sub(start)

		traceID, _ := c.Get(TraceIDKey)

		if raw != "" {
			path = path + "?" + raw
		}

		logger.Log(logger.Info, logger.CategoryAPI, "Request",
			zap.String("method", c.Request.Method),
			zap.String("path", path),
			zap.Int("status", c.Writer.Status()),
			zap.Duration("latency", latency),
			zap.Any("trace_id", traceID),
			zap.String("ip", c.ClientIP()),
		)
	}
}
