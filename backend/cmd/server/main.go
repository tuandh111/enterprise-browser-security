package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/enterprise-browser-security/backend/internal/config"
	"github.com/enterprise-browser-security/backend/internal/delivery/http/handler"
	"github.com/enterprise-browser-security/backend/internal/delivery/http/middleware"
	"github.com/enterprise-browser-security/backend/internal/delivery/websocket"
	"github.com/enterprise-browser-security/backend/internal/logger"
	"github.com/enterprise-browser-security/backend/internal/repository"
	"github.com/enterprise-browser-security/backend/internal/usecase"
	"github.com/enterprise-browser-security/backend/pkg/adclient"
	"github.com/enterprise-browser-security/backend/pkg/jwt"
	"github.com/labstack/echo/v4"
	echoMiddleware "github.com/labstack/echo/v4/middleware"
	_ "github.com/enterprise-browser-security/backend/docs"
	echoSwagger "github.com/swaggo/echo-swagger"
)

// @title Enterprise Browser Security API
// @version 1.0.0
// @description Enterprise Browser Security Platform API for managing devices, policies, users, and audit logs
// @termsOfService http://enterprise.local/terms
// @contact.name Enterprise Security Team
// @contact.email security@enterprise.local
// @license.name Enterprise License
// @license.url http://enterprise.local/license
// @host api.enterprise.local
// @BasePath /api/v1
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.
func main() {
	cfg := config.Load()
	log := logger.New(cfg.LogLevel, cfg.LogFormat, cfg.LogOutput)

	log.Info("Starting Enterprise Browser Security Platform")
	log.Info(fmt.Sprintf("Environment: %s", cfg.Environment))

	// Initialize database
	db, err := repository.NewPostgresDB(cfg.Database)
	if err != nil {
		log.Fatal("Failed to connect to database", err)
	}
	defer func() {
		if sqlDB, err := db.DB(); err == nil {
			sqlDB.Close()
		}
	}()

	// Run migrations
	if err := repository.RunMigrations(db); err != nil {
		log.Fatal("Failed to run migrations", err)
	}

	// Initialize Redis
	redisClient := repository.NewRedisClient(cfg.Redis)
	defer redisClient.Close()

	// Initialize repositories
	userRepo := repository.NewUserRepository(db, redisClient)
	deviceRepo := repository.NewDeviceRepository(db, redisClient)
	policyRepo := repository.NewPolicyRepository(db, redisClient)
	auditRepo := repository.NewAuditRepository(db, redisClient)
	departmentRepo := repository.NewDepartmentRepository(db, redisClient)
	fileRuleRepo := repository.NewFileRuleRepository(db, redisClient)
	urlRuleRepo := repository.NewURLRuleRepository(db, redisClient)

	// Initialize AD client
	adClient, err := adclient.New(cfg.AD)
	if err != nil {
		log.Warn("AD client initialization failed, continuing without AD", err)
		adClient = nil
	}

	// Initialize JWT manager
	jwtManager := jwt.NewManager(cfg.JWT)

	// Initialize use cases
	authUC := usecase.NewAuthUseCase(userRepo, jwtManager, adClient, cfg.Security.BcryptCost)
	deviceUC := usecase.NewDeviceUseCase(deviceRepo, policyRepo, auditRepo)
	policyUC := usecase.NewPolicyUseCase(policyRepo, urlRuleRepo, fileRuleRepo, deviceRepo, auditRepo)
	userUC := usecase.NewUserUseCase(userRepo, departmentRepo, adClient)
	auditUC := usecase.NewAuditUseCase(auditRepo)
	departmentUC := usecase.NewDepartmentUseCase(departmentRepo)
	reportUC := usecase.NewReportUseCase(auditRepo, deviceRepo, userRepo)
	extensionUC := usecase.NewExtensionUseCase(deviceRepo, policyRepo, urlRuleRepo, fileRuleRepo, auditRepo)

	// Initialize WebSocket hub
	wsHub := websocket.NewHub(log)
	go wsHub.Run()

	// Initialize handlers
	handlers := handler.NewHandlers(
		authUC,
		deviceUC,
		policyUC,
		userUC,
		auditUC,
		departmentUC,
		reportUC,
		extensionUC,
		jwtManager,
		log,
		wsHub,
	)

	// Initialize Echo
	e := echo.New()
	e.HideBanner = true
	e.HidePort = true

	// Middleware
	e.Use(echoMiddleware.Recover())
	e.Use(echoMiddleware.CORSWithConfig(echoMiddleware.CORSConfig{
		AllowOrigins:     cfg.CORS.AllowedOrigins,
		AllowMethods:     cfg.CORS.AllowedMethods,
		AllowHeaders:     cfg.CORS.AllowedHeaders,
		AllowCredentials: true,
	}))
	e.Use(middleware.RequestID())
	e.Use(middleware.Logger(log))
	e.Use(middleware.RateLimiter(redisClient, cfg.Security.RateLimitRequests, cfg.Security.RateLimitWindow))

	// Static files for swagger
	e.GET("/swagger/*", echoSwagger.WrapHandler)

	// Health check
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{
			"status":    "healthy",
			"service":   "enterprise-browser-security",
			"version":   "1.0.0",
			"timestamp": time.Now().UTC().Format(time.RFC3339),
		})
	})

	// API Routes
	api := e.Group("/api/v1")

	// Public routes
	api.POST("/auth/login", handlers.Auth.Login)
	api.POST("/auth/refresh", handlers.Auth.Refresh)
	api.POST("/auth/logout", handlers.Auth.Logout)
	api.POST("/extension/register", handlers.Extension.RegisterDevice)
	api.POST("/extension/heartbeat", handlers.Extension.Heartbeat)
	api.GET("/extension/policy/:deviceId", handlers.Extension.GetPolicy)
	api.POST("/extension/audit", handlers.Extension.SubmitAudit)
	api.POST("/extension/validate-url", handlers.Extension.ValidateURL)
	api.POST("/extension/validate-file", handlers.Extension.ValidateFile)

	// WebSocket endpoint for real-time updates
	api.GET("/ws", handlers.Extension.WebSocket)

	// Protected routes
	protected := api.Group("")
	protected.Use(middleware.JWTAuth(jwtManager, log))
	protected.Use(middleware.RBAC(log))

	// Device routes
	protected.GET("/devices", handlers.Device.List)
	protected.GET("/devices/:id", handlers.Device.Get)
	protected.POST("/devices", handlers.Device.Create, middleware.RequirePermission("devices:write"))
	protected.PUT("/devices/:id", handlers.Device.Update, middleware.RequirePermission("devices:write"))
	protected.DELETE("/devices/:id", handlers.Device.Delete, middleware.RequirePermission("devices:delete"))
	protected.GET("/devices/:id/policies", handlers.Device.GetPolicies)
	protected.POST("/devices/:id/sync", handlers.Device.Sync, middleware.RequirePermission("devices:sync"))

	// Policy routes
	protected.GET("/policies", handlers.Policy.List)
	protected.GET("/policies/:id", handlers.Policy.Get)
	protected.POST("/policies", handlers.Policy.Create, middleware.RequirePermission("policies:write"))
	protected.PUT("/policies/:id", handlers.Policy.Update, middleware.RequirePermission("policies:write"))
	protected.DELETE("/policies/:id", handlers.Policy.Delete, middleware.RequirePermission("policies:delete"))
	protected.POST("/policies/:id/assign", handlers.Policy.Assign, middleware.RequirePermission("policies:assign"))
	protected.POST("/policies/:id/activate", handlers.Policy.Activate, middleware.RequirePermission("policies:write"))
	protected.POST("/policies/:id/deactivate", handlers.Policy.Deactivate, middleware.RequirePermission("policies:write"))

	// URL Rule routes
	protected.GET("/url-rules", handlers.Policy.ListURLRules)
	protected.POST("/url-rules", handlers.Policy.CreateURLRule, middleware.RequirePermission("policies:write"))
	protected.PUT("/url-rules/:id", handlers.Policy.UpdateURLRule, middleware.RequirePermission("policies:write"))
	protected.DELETE("/url-rules/:id", handlers.Policy.DeleteURLRule, middleware.RequirePermission("policies:delete"))

	// File Rule routes
	protected.GET("/file-rules", handlers.Policy.ListFileRules)
	protected.POST("/file-rules", handlers.Policy.CreateFileRule, middleware.RequirePermission("policies:write"))
	protected.PUT("/file-rules/:id", handlers.Policy.UpdateFileRule, middleware.RequirePermission("policies:write"))
	protected.DELETE("/file-rules/:id", handlers.Policy.DeleteFileRule, middleware.RequirePermission("policies:delete"))

	// User routes
	protected.GET("/users", handlers.User.List)
	protected.GET("/users/:id", handlers.User.Get)
	protected.POST("/users", handlers.User.Create, middleware.RequirePermission("users:write"))
	protected.PUT("/users/:id", handlers.User.Update, middleware.RequirePermission("users:write"))
	protected.DELETE("/users/:id", handlers.User.Delete, middleware.RequirePermission("users:delete"))
	protected.PUT("/users/:id/roles", handlers.User.UpdateRoles, middleware.RequirePermission("users:admin"))
	protected.GET("/users/:id/devices", handlers.User.GetDevices)

	// Department routes
	protected.GET("/departments", handlers.Department.List)
	protected.GET("/departments/:id", handlers.Department.Get)
	protected.POST("/departments", handlers.Department.Create, middleware.RequirePermission("departments:write"))
	protected.PUT("/departments/:id", handlers.Department.Update, middleware.RequirePermission("departments:write"))
	protected.DELETE("/departments/:id", handlers.Department.Delete, middleware.RequirePermission("departments:delete"))
	protected.GET("/departments/:id/users", handlers.Department.GetUsers)
	protected.GET("/departments/:id/devices", handlers.Department.GetDevices)

	// Audit routes
	protected.GET("/audit-logs", handlers.Audit.List)
	protected.GET("/audit-logs/:id", handlers.Audit.Get)
	protected.GET("/audit-logs/export", handlers.Audit.Export, middleware.RequirePermission("audit:export"))
	protected.GET("/audit-logs/stats", handlers.Audit.Stats)

	// Report routes
	protected.GET("/reports/dashboard", handlers.Report.Dashboard)
	protected.GET("/reports/devices", handlers.Report.DeviceReport)
	protected.GET("/reports/policies", handlers.Report.PolicyReport)
	protected.GET("/reports/security", handlers.Report.SecurityReport)
	protected.GET("/reports/compliance", handlers.Report.ComplianceReport)

	// Admin routes
	admin := protected.Group("/admin", middleware.RequirePermission("admin:full"))
	admin.GET("/settings", handlers.Admin.GetSettings)
	admin.PUT("/settings", handlers.Admin.UpdateSettings)
	admin.POST("/sync-ad", handlers.Admin.SyncAD)
	admin.GET("/system-stats", handlers.Admin.SystemStats)

	// Start server
	go func() {
		addr := fmt.Sprintf("%s:%s", cfg.Server.Host, cfg.Server.Port)
		log.Info(fmt.Sprintf("Server starting on %s", addr))
		if err := e.Start(addr); err != nil && err != http.ErrServerClosed {
			log.Fatal("Server failed to start", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := e.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown", err)
	}

	log.Info("Server exited gracefully")
}
