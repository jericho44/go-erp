package middleware

import (
	"fmt"
	"net/http"
	"runtime/debug"
	"sync"
	"time"

	"go-boilerplate/internal/constants"
	apperr "go-boilerplate/internal/errors"
	"go-boilerplate/internal/helpers"
	"go-boilerplate/internal/logger"
	"go-boilerplate/internal/response"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// RequestID injects X-Request-ID and X-Correlation-ID into context and headers
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		rid := c.GetHeader("X-Request-ID")
		if rid == "" {
			rid = helpers.GenerateUUID()
		}

		cid := c.GetHeader("X-Correlation-ID")
		if cid == "" {
			cid = rid // Correlation ID defaults to Request ID
		}

		c.Set(string(constants.RequestIDKey), rid)
		c.Set(string(constants.CorrelationIDKey), cid)

		c.Writer.Header().Set("X-Request-ID", rid)
		c.Writer.Header().Set("X-Correlation-ID", cid)

		c.Next()
	}
}

// RequestLogger logs incoming and outgoing API request details with correlation info
func RequestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		query := c.Request.URL.RawQuery

		// Continue execution
		c.Next()

		latency := time.Since(start)
		status := c.Writer.Status()
		clientIP := c.ClientIP()
		method := c.Request.Method

		rid, _ := c.Get(string(constants.RequestIDKey))
		cid, _ := c.Get(string(constants.CorrelationIDKey))

		fields := []zap.Field{
			zap.Int("status", status),
			zap.String("method", method),
			zap.String("path", path),
			zap.String("query", query),
			zap.String("ip", clientIP),
			zap.Duration("latency", latency),
			zap.Any("request_id", rid),
			zap.Any("correlation_id", cid),
		}

		if status >= 500 {
			logger.Error("Server error processed", fields...)
		} else if status >= 400 {
			logger.Warn("Client warning processed", fields...)
		} else {
			logger.Info("Request processed", fields...)
		}
	}
}

// Recovery intercepts panics, logs execution stack trace, and returns 500
func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				rid, _ := c.Get(string(constants.RequestIDKey))
				cid, _ := c.Get(string(constants.CorrelationIDKey))

				logger.Error("Recovery middleware intercepted panic",
					zap.Any("error", err),
					zap.String("stack", string(debug.Stack())),
					zap.Any("request_id", rid),
					zap.Any("correlation_id", cid),
				)

				response.Error(
					c,
					http.StatusInternalServerError,
					"An internal error occurred",
					string(apperr.ErrCodeSystem),
					fmt.Sprintf("%v", err),
				)
				c.Abort()
			}
		}()
		c.Next()
	}
}

// CORS defines cross-origin resource sharing headers
func CORS() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With, X-Request-ID, X-Correlation-ID")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE, PATCH")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

// ClientLimiter stores IP-based client bucket status
type ClientLimiter struct {
	tokens     float64
	lastAccess time.Time
}

var (
	limitersMu sync.Mutex
	limiters   = make(map[string]*ClientLimiter)
)

// RateLimiter implements a simple memory-based Token Bucket rate limiting middleware
func RateLimiter(rate float64, capacity float64) gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()

		limitersMu.Lock()
		client, exists := limiters[ip]
		now := time.Now()

		if !exists {
			client = &ClientLimiter{
				tokens:     capacity,
				lastAccess: now,
			}
			limiters[ip] = client
		}

		// Calculate tokens replenishment
		elapsed := now.Sub(client.lastAccess).Seconds()
		client.tokens += elapsed * rate
		if client.tokens > capacity {
			client.tokens = capacity
		}
		client.lastAccess = now

		if client.tokens < 1.0 {
			limitersMu.Unlock()
			response.Error(
				c,
				http.StatusTooManyRequests,
				"Too many requests. Please try again later.",
				string(apperr.ErrCodeSystem),
				nil,
			)
			c.Abort()
			return
		}

		client.tokens -= 1.0
		limitersMu.Unlock()

		c.Next()
	}
}
