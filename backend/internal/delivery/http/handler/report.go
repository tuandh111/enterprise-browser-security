package handler

import (
	"net/http"
	"time"

	"github.com/enterprise-browser-security/backend/internal/logger"
	"github.com/enterprise-browser-security/backend/internal/usecase"
	"github.com/labstack/echo/v4"
)

type ReportHandler struct {
	reportUC *usecase.ReportUseCase
	log      *logger.Logger
}

func NewReportHandler(reportUC *usecase.ReportUseCase, log *logger.Logger) *ReportHandler {
	return &ReportHandler{reportUC: reportUC, log: log}
}

func (h *ReportHandler) Dashboard(c echo.Context) error {
	stats, err := h.reportUC.Dashboard(c.Request().Context())
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, stats)
}

func (h *ReportHandler) DeviceReport(c echo.Context) error {
	startDate := time.Now().UTC().AddDate(0, 0, -30)
	endDate := time.Now().UTC()
	stats, err := h.reportUC.DeviceReport(c.Request().Context(), startDate, endDate)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, stats)
}

func (h *ReportHandler) PolicyReport(c echo.Context) error {
	stats, err := h.reportUC.PolicyReport(c.Request().Context())
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, stats)
}

func (h *ReportHandler) SecurityReport(c echo.Context) error {
	startDate := time.Now().UTC().AddDate(0, 0, -30)
	endDate := time.Now().UTC()
	stats, err := h.reportUC.SecurityReport(c.Request().Context(), startDate, endDate)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, stats)
}

func (h *ReportHandler) ComplianceReport(c echo.Context) error {
	stats, err := h.reportUC.ComplianceReport(c.Request().Context())
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, stats)
}
