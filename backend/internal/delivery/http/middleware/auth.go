package middleware

import (
	"net/http"
	"strings"

	"github.com/enterprise-browser-security/backend/internal/logger"
	"github.com/enterprise-browser-security/backend/pkg/jwt"
	"github.com/labstack/echo/v4"
)

func JWTAuth(jwtManager *jwt.Manager, log *logger.Logger) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			authHeader := c.Request().Header.Get("Authorization")
			if authHeader == "" {
				return c.JSON(http.StatusUnauthorized, map[string]string{
					"error": "missing authorization header",
				})
			}

			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
				return c.JSON(http.StatusUnauthorized, map[string]string{
					"error": "invalid authorization header format",
				})
			}

			token := parts[1]
			claims, err := jwtManager.ValidateAccessToken(token)
			if err != nil {
				log.WithField("error", err).Warn("Invalid JWT token")
				return c.JSON(http.StatusUnauthorized, map[string]string{
					"error": "invalid or expired token",
				})
			}

			c.Set("user_id", claims.UserID)
			c.Set("user_roles", claims.Roles)
			c.Set("claims", claims)

			return next(c)
		}
	}
}

func RequirePermission(permission string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			roles, ok := c.Get("user_roles").([]string)
			if !ok {
				return c.JSON(http.StatusForbidden, map[string]string{
					"error": "insufficient permissions",
				})
			}

			// Check if user has the required permission or is super_admin
			for _, role := range roles {
				if role == "super_admin" || role == "admin" {
					return next(c)
				}
			}

			// For specific permissions, check role-based access
			if hasPermission(roles, permission) {
				return next(c)
			}

			return c.JSON(http.StatusForbidden, map[string]string{
				"error": "insufficient permissions for this operation",
			})
		}
	}
}

func hasPermission(roles []string, permission string) bool {
	permissionMap := map[string][]string{
		"devices:write":    {"admin", "operator"},
		"devices:delete":   {"admin"},
		"devices:sync":     {"admin", "operator"},
		"policies:write":   {"admin", "operator"},
		"policies:delete":  {"admin"},
		"policies:assign":  {"admin", "operator"},
		"users:write":      {"admin"},
		"users:delete":     {"admin"},
		"users:admin":      {"admin"},
		"departments:write": {"admin"},
		"departments:delete": {"admin"},
		"audit:export":     {"admin", "operator"},
		"admin:full":       {"super_admin"},
	}

	allowedRoles, exists := permissionMap[permission]
	if !exists {
		return false
	}

	for _, role := range roles {
		for _, allowed := range allowedRoles {
			if role == allowed {
				return true
			}
		}
	}
	return false
}
