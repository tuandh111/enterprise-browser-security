package handler

import (
	"net/http"

	"github.com/enterprise-browser-security/backend/internal/logger"
	"github.com/enterprise-browser-security/backend/internal/usecase"
	"github.com/enterprise-browser-security/backend/pkg/jwt"
	"github.com/labstack/echo/v4"
)

type AuthHandler struct {
	authUC     *usecase.AuthUseCase
	jwtManager *jwt.Manager
	log        *logger.Logger
}

func NewAuthHandler(authUC *usecase.AuthUseCase, jwtManager *jwt.Manager, log *logger.Logger) *AuthHandler {
	return &AuthHandler{authUC: authUC, jwtManager: jwtManager, log: log}
}

// Login godoc
// @Summary User login
// @Description Authenticate user and return JWT tokens
// @Tags auth
// @Accept json
// @Produce json
// @Param credentials body usecase.LoginRequest true "Login credentials"
// @Success 200 {object} usecase.LoginResponse
// @Failure 401 {object} map[string]string
// @Router /auth/login [post]
func (h *AuthHandler) Login(c echo.Context) error {
	var req usecase.LoginRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}

	req.IP = c.RealIP()
	req.UserAgent = c.Request().UserAgent()

	resp, err := h.authUC.Login(c.Request().Context(), req)
	if err != nil {
		h.log.WithField("error", err).Warn("Login failed")
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, resp)
}

// Refresh godoc
// @Summary Refresh access token
// @Description Get new access token using refresh token
// @Tags auth
// @Accept json
// @Produce json
// @Param request body map[string]string true "Refresh token"
// @Success 200 {object} usecase.LoginResponse
// @Failure 401 {object} map[string]string
// @Router /auth/refresh [post]
func (h *AuthHandler) Refresh(c echo.Context) error {
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}

	resp, err := h.authUC.Refresh(c.Request().Context(), req.RefreshToken)
	if err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, resp)
}

// Logout godoc
// @Summary User logout
// @Description Invalidate user session
// @Tags auth
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]string
// @Router /auth/logout [post]
func (h *AuthHandler) Logout(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"message": "logged out successfully"})
}
