package handler

import (
	"net/http"

	"github.com/enterprise-browser-security/backend/internal/logger"
	"github.com/enterprise-browser-security/backend/internal/usecase"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type DeviceHandler struct {
	deviceUC *usecase.DeviceUseCase
	log      *logger.Logger
}

func NewDeviceHandler(deviceUC *usecase.DeviceUseCase, log *logger.Logger) *DeviceHandler {
	return &DeviceHandler{deviceUC: deviceUC, log: log}
}

func (h *DeviceHandler) List(c echo.Context) error {
	page := 1
	limit := 20
	c.Bind(&struct{ Page, Limit int }{page, limit})

	devices, total, err := h.deviceUC.List(c.Request().Context(), (page-1)*limit, limit, nil)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"data":  devices,
		"total": total,
		"page":  page,
		"limit": limit,
	})
}

func (h *DeviceHandler) Get(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid device ID"})
	}

	device, err := h.deviceUC.GetByID(c.Request().Context(), id)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "device not found"})
	}

	return c.JSON(http.StatusOK, device)
}

func (h *DeviceHandler) Create(c echo.Context) error {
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

func (h *DeviceHandler) Update(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid device ID"})
	}

	var req usecase.UpdateDeviceRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}

	device, err := h.deviceUC.Update(c.Request().Context(), id, req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, device)
}

func (h *DeviceHandler) Delete(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid device ID"})
	}

	if err := h.deviceUC.Delete(c.Request().Context(), id); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "device deleted"})
}

func (h *DeviceHandler) GetPolicies(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid device ID"})
	}

	policies, err := h.deviceUC.GetPolicies(c.Request().Context(), id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, policies)
}

func (h *DeviceHandler) Sync(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid device ID"})
	}

	device, policies, err := h.deviceUC.SyncPolicies(c.Request().Context(), id.String())
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"device":   device,
		"policies": policies,
	})
}
