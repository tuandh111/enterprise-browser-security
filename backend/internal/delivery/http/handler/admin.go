package handler

import (
	"net/http"

	"github.com/enterprise-browser-security/backend/internal/logger"
	"github.com/labstack/echo/v4"
)

type AdminHandler struct {
	log *logger.Logger
}

func NewAdminHandler(log *logger.Logger) *AdminHandler {
	return &AdminHandler{log: log}
}

func (h *AdminHandler) GetSettings(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]interface{}{
		"audit_retention_days": 90,
		"max_login_attempts":   5,
		"lockout_duration":     30,
		"require_mfa":          false,
		"session_timeout":      60,
	})
}

func (h *AdminHandler) UpdateSettings(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"message": "settings updated"})
}

func (h *AdminHandler) SyncAD(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"message": "AD sync initiated"})
}

func (h *AdminHandler) SystemStats(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]interface{}{
		"cpu_usage":    "12%",
		"memory_usage": "45%",
		"disk_usage":   "23%",
		"uptime":       "72h",
	})
}
