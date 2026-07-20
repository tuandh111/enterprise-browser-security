package usecase

import (
	"context"
	"time"

	"github.com/enterprise-browser-security/backend/internal/domain"
	"github.com/google/uuid"
)

// UserRepository interface
type UserRepository interface {
	Create(ctx context.Context, user *domain.User) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error)
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
	GetByUsername(ctx context.Context, username string) (*domain.User, error)
	GetFirstUser(ctx context.Context) (*domain.User, error) 
	List(ctx context.Context, offset, limit int, filters map[string]interface{}) ([]domain.User, int64, error)
	Update(ctx context.Context, user *domain.User) error
	Delete(ctx context.Context, id uuid.UUID) error
	UpdateLastLogin(ctx context.Context, id uuid.UUID, ip string) error
	IncrementFailedLogins(ctx context.Context, id uuid.UUID) error
	LockAccount(ctx context.Context, id uuid.UUID, until time.Time) error
}

// DeviceRepository interface
type DeviceRepository interface {
	Create(ctx context.Context, device *domain.Device) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Device, error)
	GetByUUID(ctx context.Context, deviceUUID string) (*domain.Device, error)
	List(ctx context.Context, offset, limit int, filters map[string]interface{}) ([]domain.Device, int64, error)
	Update(ctx context.Context, device *domain.Device) error
	UpdateLastSeen(ctx context.Context, id uuid.UUID, ip string) error
	UpdateStatus(ctx context.Context, id uuid.UUID, status domain.DeviceStatus) error
	UpdateOfflinePolicy(ctx context.Context, id uuid.UUID, policy []byte) error
	Delete(ctx context.Context, id uuid.UUID) error
	GetByDepartment(ctx context.Context, deptID uuid.UUID) ([]domain.Device, error)
	GetByUser(ctx context.Context, userID uuid.UUID) ([]domain.Device, error)
	GetStaleDevices(ctx context.Context, threshold time.Time) ([]domain.Device, error)
	AssignPolicies(ctx context.Context, deviceID uuid.UUID, policyIDs []uuid.UUID) error
	CountByStatus(ctx context.Context) (map[string]int64, error)
}

// PolicyRepository interface
type PolicyRepository interface {
	Create(ctx context.Context, policy *domain.Policy) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Policy, error)
	List(ctx context.Context, offset, limit int, filters map[string]interface{}) ([]domain.Policy, int64, error)
	Update(ctx context.Context, policy *domain.Policy) error
	Delete(ctx context.Context, id uuid.UUID) error
	GetActivePolicies(ctx context.Context) ([]domain.Policy, error)
	GetPoliciesForDevice(ctx context.Context, deviceID uuid.UUID) ([]domain.Policy, error)
	GetGlobalPolicies(ctx context.Context) ([]domain.Policy, error)
	AssignToDevice(ctx context.Context, policyID, deviceID uuid.UUID) error
	RemoveFromDevice(ctx context.Context, policyID, deviceID uuid.UUID) error
	AssignToDepartment(ctx context.Context, policyID, deptID uuid.UUID) error
}

// URLRuleRepository interface
type URLRuleRepository interface {
	Create(ctx context.Context, rule *domain.URLRule) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.URLRule, error)
	ListByPolicy(ctx context.Context, policyID uuid.UUID) ([]domain.URLRule, error)
	Update(ctx context.Context, rule *domain.URLRule) error
	Delete(ctx context.Context, id uuid.UUID) error
	GetActiveRules(ctx context.Context) ([]domain.URLRule, error)
}

// FileRuleRepository interface
type FileRuleRepository interface {
	Create(ctx context.Context, rule *domain.FileRule) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.FileRule, error)
	ListByPolicy(ctx context.Context, policyID uuid.UUID) ([]domain.FileRule, error)
	Update(ctx context.Context, rule *domain.FileRule) error
	Delete(ctx context.Context, id uuid.UUID) error
	GetActiveRules(ctx context.Context) ([]domain.FileRule, error)
}

// AuditRepository interface
type AuditRepository interface {
	Create(ctx context.Context, log *domain.AuditLog) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.AuditLog, error)
	List(ctx context.Context, offset, limit int, filters map[string]interface{}) ([]domain.AuditLog, int64, error)
	GetStats(ctx context.Context, startDate, endDate time.Time) (map[string]interface{}, error)
	GetEventsByDevice(ctx context.Context, deviceID uuid.UUID, limit int) ([]domain.AuditLog, error)
	CleanupOldLogs(ctx context.Context, retentionDays int) (int64, error)
}

// DepartmentRepository interface
type DepartmentRepository interface {
	Create(ctx context.Context, dept *domain.Department) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Department, error)
	List(ctx context.Context, offset, limit int, filters map[string]interface{}) ([]domain.Department, int64, error)
	Update(ctx context.Context, dept *domain.Department) error
	Delete(ctx context.Context, id uuid.UUID) error
	GetUsers(ctx context.Context, deptID uuid.UUID) ([]domain.User, error)
	GetDevices(ctx context.Context, deptID uuid.UUID) ([]domain.Device, error)
}
