package handler

import (
	"net/http"
	"strconv"

	"github.com/enterprise-browser-security/backend/internal/logger"
	"github.com/enterprise-browser-security/backend/internal/usecase"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type AuditHandler struct {
	auditUC *usecase.AuditUseCase
	log     *logger.Logger
}

func NewAuditHandler(auditUC *usecase.AuditUseCase, log *logger.Logger) *AuditHandler {
	return &AuditHandler{auditUC: auditUC, log: log}
}

func (h *AuditHandler) List(c echo.Context) error {
	page, _ := strconv.Atoi(c.QueryParam("page"))
	if page < 1 {
		page = 1
	}
	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	if limit < 1 {
		limit = 20
	}

	filters := map[string]interface{}{}
	if eventType := c.QueryParam("event_type"); eventType != "" {
		filters["event_type"] = eventType
	}
	if severity := c.QueryParam("severity"); severity != "" {
		filters["severity"] = severity
	}

	logs, total, err := h.auditUC.List(c.Request().Context(), (page-1)*limit, limit, filters)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{
		"data":  logs,
		"total": total,
		"page":  page,
		"limit": limit,
	})
}

func (h *AuditHandler) Get(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid log ID"})
	}
	log, err := h.auditUC.GetByID(c.Request().Context(), id)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "log not found"})
	}
	return c.JSON(http.StatusOK, log)
}

func (h *AuditHandler) Export(c echo.Context) error {
	format := c.QueryParam("format")
	if format == "" {
		format = "csv"
	}
	data, err := h.auditUC.Export(c.Request().Context(), format, nil)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	c.Response().Header().Set("Content-Type", "text/csv")
	c.Response().Header().Set("Content-Disposition", "attachment; filename=audit_logs.csv")
	return c.Blob(http.StatusOK, "text/csv", data)
}

func (h *AuditHandler) Stats(c echo.Context) error {
	days, _ := strconv.Atoi(c.QueryParam("days"))
	if days < 1 {
		days = 7
	}
	stats, err := h.auditUC.GetStats(c.Request().Context(), days)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, stats)
}
