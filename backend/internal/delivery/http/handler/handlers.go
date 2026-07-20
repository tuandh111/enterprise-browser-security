package handler

import (
	"github.com/enterprise-browser-security/backend/internal/delivery/websocket"
	"github.com/enterprise-browser-security/backend/internal/logger"
	"github.com/enterprise-browser-security/backend/internal/usecase"
	"github.com/enterprise-browser-security/backend/pkg/jwt"
)

type Handlers struct {
	Auth       *AuthHandler
	Device     *DeviceHandler
	Policy     *PolicyHandler
	User       *UserHandler
	Audit      *AuditHandler
	Department *DepartmentHandler
	Report     *ReportHandler
	Admin      *AdminHandler
	Extension  *ExtensionHandler
}

func NewHandlers(
	authUC *usecase.AuthUseCase,
	deviceUC *usecase.DeviceUseCase,
	policyUC *usecase.PolicyUseCase,
	userUC *usecase.UserUseCase,
	auditUC *usecase.AuditUseCase,
	deptUC *usecase.DepartmentUseCase,
	reportUC *usecase.ReportUseCase,
	extUC *usecase.ExtensionUseCase,
	jwtManager *jwt.Manager,
	log *logger.Logger,
	wsHub *websocket.Hub,
) *Handlers {
	return &Handlers{
		Auth:       NewAuthHandler(authUC, jwtManager, log),
		Device:     NewDeviceHandler(deviceUC, log),
		Policy:     NewPolicyHandler(policyUC, log),
		User:       NewUserHandler(userUC, log),
		Audit:      NewAuditHandler(auditUC, log),
		Department: NewDepartmentHandler(deptUC, log),
		Report:     NewReportHandler(reportUC, log),
		Admin:      NewAdminHandler(log),
		Extension:  NewExtensionHandler(extUC, deviceUC, log, wsHub),
	}
}
