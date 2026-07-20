package handler

import (
	"net/http"

	"github.com/enterprise-browser-security/backend/internal/logger"
	"github.com/enterprise-browser-security/backend/internal/usecase"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

type DepartmentHandler struct {
	deptUC *usecase.DepartmentUseCase
	log    *logger.Logger
}

func NewDepartmentHandler(deptUC *usecase.DepartmentUseCase, log *logger.Logger) *DepartmentHandler {
	return &DepartmentHandler{deptUC: deptUC, log: log}
}

func (h *DepartmentHandler) List(c echo.Context) error {
	page := 1
	limit := 20
	depts, total, err := h.deptUC.List(c.Request().Context(), (page-1)*limit, limit, nil)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"data": depts, "total": total})
}

func (h *DepartmentHandler) Get(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid department ID"})
	}
	dept, err := h.deptUC.GetByID(c.Request().Context(), id)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "department not found"})
	}
	return c.JSON(http.StatusOK, dept)
}

func (h *DepartmentHandler) Create(c echo.Context) error {
	var req usecase.CreateDepartmentRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	dept, err := h.deptUC.Create(c.Request().Context(), req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusCreated, dept)
}

func (h *DepartmentHandler) Update(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid department ID"})
	}
	var req usecase.CreateDepartmentRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	dept, err := h.deptUC.Update(c.Request().Context(), id, req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, dept)
}

func (h *DepartmentHandler) Delete(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid department ID"})
	}
	if err := h.deptUC.Delete(c.Request().Context(), id); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "department deleted"})
}

func (h *DepartmentHandler) GetUsers(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid department ID"})
	}
	users, err := h.deptUC.GetUsers(c.Request().Context(), id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, users)
}

func (h *DepartmentHandler) GetDevices(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid department ID"})
	}
	devices, err := h.deptUC.GetDevices(c.Request().Context(), id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}
	return c.JSON(http.StatusOK, devices)
}
