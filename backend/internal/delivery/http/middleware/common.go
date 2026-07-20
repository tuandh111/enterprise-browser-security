package middleware

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/enterprise-browser-security/backend/internal/logger"
	"github.com/go-redis/redis/v8"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

func RequestID() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			requestID := c.Request().Header.Get("X-Request-ID")
			if requestID == "" {
				requestID = uuid.New().String()
			}
			c.Set("request_id", requestID)
			c.Response().Header().Set("X-Request-ID", requestID)
			return next(c)
		}
	}
}

func Logger(log *logger.Logger) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			start := time.Now()
			err := next(c)
			latency := time.Since(start)

			log.WithFields(map[string]interface{}{
				"request_id":   c.Get("request_id"),
				"method":       c.Request().Method,
				"path":         c.Request().URL.Path,
				"status":       c.Response().Status,
				"latency":      latency.String(),
				"ip":           c.RealIP(),
				"user_agent":   c.Request().UserAgent(),
				"error":        err,
			}).Info("HTTP Request")

			return err
		}
	}
}

func RateLimiter(redisClient *redis.Client, maxRequests int, window time.Duration) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			ip := c.RealIP()
			key := "rate_limit:" + ip
			ctx := context.Background()

			current, err := redisClient.Get(ctx, key).Result()
			if err == redis.Nil {
				redisClient.Set(ctx, key, 1, window)
				return next(c)
			}

			count, _ := strconv.Atoi(current)
			if count >= maxRequests {
				return c.JSON(http.StatusTooManyRequests, map[string]string{
					"error": "rate limit exceeded",
				})
			}

			redisClient.Incr(ctx, key)
			return next(c)
		}
	}
}

func RBAC(log *logger.Logger) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			// RBAC is handled by RequirePermission middleware on specific routes
			return next(c)
		}
	}
}
