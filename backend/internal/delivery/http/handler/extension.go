package handler

import (
	"net/http"

	"github.com/enterprise-browser-security/backend/internal/delivery/websocket"
	"github.com/enterprise-browser-security/backend/internal/logger"
	"github.com/enterprise-browser-security/backend/internal/usecase"
	"github.com/labstack/echo/v4"
)

type ExtensionHandler struct {
	extUC    *usecase.ExtensionUseCase
	deviceUC *usecase.DeviceUseCase
	log      *logger.Logger
	wsHub    *websocket.Hub
}

func NewExtensionHandler(extUC *usecase.ExtensionUseCase, deviceUC *usecase.DeviceUseCase, log *logger.Logger, wsHub *websocket.Hub) *ExtensionHandler {
	return &ExtensionHandler{extUC: extUC, deviceUC: deviceUC, log: log, wsHub: wsHub}
}

func (h *ExtensionHandler) RegisterDevice(c echo.Context) error {
	var req usecase.RegisterDeviceRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	device, err := h.deviceUC.Register(c.Request().Context(), req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusCreated, device)
}

func (h *ExtensionHandler) Heartbeat(c echo.Context) error {
	var req struct {
		DeviceUUID string `json:"device_uuid" validate:"required"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	if err := h.deviceUC.Heartbeat(c.Request().Context(), req.DeviceUUID, c.RealIP()); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}

func (h *ExtensionHandler) GetPolicy(c echo.Context) error {
	deviceUUID := c.Param("deviceId")
	device, policies, err := h.deviceUC.SyncPolicies(c.Request().Context(), deviceUUID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{
		"device":   device,
		"policies": policies,
	})
}

func (h *ExtensionHandler) SubmitAudit(c echo.Context) error {
	var logEntry struct {
		EventType string `json:"event_type"`
		URL       string `json:"url"`
		Action    string `json:"action"`
		Result    string `json:"result"`
		Details   string `json:"details"`
	}
	if err := c.Bind(&logEntry); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "audit log submitted"})
}

func (h *ExtensionHandler) ValidateURL(c echo.Context) error {
	var req usecase.ValidateURLRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	result, err := h.extUC.ValidateURL(c.Request().Context(), req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, result)
}

func (h *ExtensionHandler) ValidateFile(c echo.Context) error {
	var req usecase.ValidateFileRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	result, err := h.extUC.ValidateFile(c.Request().Context(), req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, result)
}

func (h *ExtensionHandler) WebSocket(c echo.Context) error {
	websocket.ServeWs(h.wsHub, c.Response(), c.Request())
	return nil
}
