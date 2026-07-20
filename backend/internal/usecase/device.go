package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/enterprise-browser-security/backend/internal/domain"
	"github.com/google/uuid"
)

type DeviceUseCase struct {
	deviceRepo DeviceRepository
	policyRepo PolicyRepository
	auditRepo  AuditRepository
}

func NewDeviceUseCase(deviceRepo DeviceRepository, policyRepo PolicyRepository, auditRepo AuditRepository) *DeviceUseCase {
	return &DeviceUseCase{
		deviceRepo: deviceRepo,
		policyRepo: policyRepo,
		auditRepo:  auditRepo,
	}
}

type RegisterDeviceRequest struct {
	DeviceUUID       string   `json:"device_uuid" validate:"required"`
	Hostname         string   `json:"hostname" validate:"required"`
	Username         string   `json:"username"`
	ADUsername       string   `json:"ad_username"`
	ADGroups         []string `json:"ad_groups"`
	OSVersion        string   `json:"os_version"`
	BrowserVersion   string   `json:"browser_version"`
	ExtensionVersion string   `json:"extension_version"`
	IPAddress        string   `json:"ip_address"`
	MACAddress       string   `json:"mac_address"`
}

type UpdateDeviceRequest struct {
	Hostname         string            `json:"hostname"`
	Username         string            `json:"username"`
	ADUsername       string            `json:"ad_username"`
	ADGroups         []string          `json:"ad_groups"`
	OSVersion        string            `json:"os_version"`
	BrowserVersion   string            `json:"browser_version"`
	ExtensionVersion string            `json:"extension_version"`
	DepartmentID     *uuid.UUID        `json:"department_id"`
	Status           domain.DeviceStatus `json:"status"`
	IsCompliant      bool              `json:"is_compliant"`
}

func (uc *DeviceUseCase) Register(ctx context.Context, req RegisterDeviceRequest) (*domain.Device, error) {
	// Check if device already exists
	existing, err := uc.deviceRepo.GetByUUID(ctx, req.DeviceUUID)
	if err == nil && existing != nil {
		// Update existing device
		existing.Hostname = req.Hostname
		existing.Username = req.Username
		existing.ADUsername = req.ADUsername
		existing.ADGroups = req.ADGroups
		existing.OSVersion = req.OSVersion
		existing.BrowserVersion = req.BrowserVersion
		existing.ExtensionVersion = req.ExtensionVersion
		existing.IPAddress = req.IPAddress
		existing.MACAddress = req.MACAddress
		existing.LastSeenAt = timePtr(time.Now().UTC())

		if err := uc.deviceRepo.Update(ctx, existing); err != nil {
			return nil, fmt.Errorf("failed to update device: %w", err)
		}

		uc.auditRepo.Create(ctx, &domain.AuditLog{
			EventType: domain.AuditEventDeviceRegistered,
			Severity:  domain.SeverityLow,
			DeviceID:  &existing.ID,
			Action:    "device_re_registered",
			Result:    "success",
			Details:   fmt.Sprintf("Device %s re-registered", req.Hostname),
			IPAddress: req.IPAddress,
			Hostname:  req.Hostname,
			Username:  req.Username,
		})

		return existing, nil
	}

	// Create new device
	device := &domain.Device{
		DeviceUUID:       req.DeviceUUID,
		Hostname:         req.Hostname,
		Username:         req.Username,
		ADUsername:       req.ADUsername,
		ADGroups:         req.ADGroups,
		OSVersion:        req.OSVersion,
		BrowserVersion:   req.BrowserVersion,
		ExtensionVersion: req.ExtensionVersion,
		IPAddress:        req.IPAddress,
		MACAddress:       req.MACAddress,
		Status:           domain.DeviceStatusPending,
		LastSeenAt:       timePtr(time.Now().UTC()),
	}

	if err := uc.deviceRepo.Create(ctx, device); err != nil {
		return nil, fmt.Errorf("failed to create device: %w", err)
	}

	uc.auditRepo.Create(ctx, &domain.AuditLog{
		EventType: domain.AuditEventDeviceRegistered,
		Severity:  domain.SeverityLow,
		DeviceID:  &device.ID,
		Action:    "device_registered",
		Result:    "success",
		Details:   fmt.Sprintf("New device %s registered", req.Hostname),
		IPAddress: req.IPAddress,
		Hostname:  req.Hostname,
		Username:  req.Username,
	})

	return device, nil
}

func (uc *DeviceUseCase) GetByID(ctx context.Context, id uuid.UUID) (*domain.Device, error) {
	return uc.deviceRepo.GetByID(ctx, id)
}

func (uc *DeviceUseCase) GetByUUID(ctx context.Context, deviceUUID string) (*domain.Device, error) {
	return uc.deviceRepo.GetByUUID(ctx, deviceUUID)
}

func (uc *DeviceUseCase) List(ctx context.Context, offset, limit int, filters map[string]interface{}) ([]domain.Device, int64, error) {
	return uc.deviceRepo.List(ctx, offset, limit, filters)
}

func (uc *DeviceUseCase) Update(ctx context.Context, id uuid.UUID, req UpdateDeviceRequest) (*domain.Device, error) {
	device, err := uc.deviceRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("device not found: %w", err)
	}

	if req.Hostname != "" {
		device.Hostname = req.Hostname
	}
	if req.Username != "" {
		device.Username = req.Username
	}
	if req.ADUsername != "" {
		device.ADUsername = req.ADUsername
	}
	if req.ADGroups != nil {
		device.ADGroups = req.ADGroups
	}
	if req.OSVersion != "" {
		device.OSVersion = req.OSVersion
	}
	if req.BrowserVersion != "" {
		device.BrowserVersion = req.BrowserVersion
	}
	if req.ExtensionVersion != "" {
		device.ExtensionVersion = req.ExtensionVersion
	}
	if req.DepartmentID != nil {
		device.DepartmentID = req.DepartmentID
	}
	if req.Status != "" {
		device.Status = req.Status
	}
	device.IsCompliant = req.IsCompliant

	if err := uc.deviceRepo.Update(ctx, device); err != nil {
		return nil, fmt.Errorf("failed to update device: %w", err)
	}

	return device, nil
}

func (uc *DeviceUseCase) Delete(ctx context.Context, id uuid.UUID) error {
	return uc.deviceRepo.Delete(ctx, id)
}

func (uc *DeviceUseCase) Heartbeat(ctx context.Context, deviceUUID string, ip string) error {
	device, err := uc.deviceRepo.GetByUUID(ctx, deviceUUID)
	if err != nil {
		return fmt.Errorf("device not found: %w", err)
	}

	if device.Status == domain.DeviceStatusBlocked {
		return fmt.Errorf("device is blocked")
	}

	return uc.deviceRepo.UpdateLastSeen(ctx, device.ID, ip)
}

func (uc *DeviceUseCase) SyncPolicies(ctx context.Context, deviceUUID string) (*domain.Device, []domain.Policy, error) {
	device, err := uc.deviceRepo.GetByUUID(ctx, deviceUUID)
	if err != nil {
		return nil, nil, fmt.Errorf("device not found: %w", err)
	}

	policies, err := uc.policyRepo.GetPoliciesForDevice(ctx, device.ID)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get policies: %w", err)
	}

	// Add global policies
	globalPolicies, err := uc.policyRepo.GetGlobalPolicies(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get global policies: %w", err)
	}
	policies = append(policies, globalPolicies...)

	// Update last sync
	uc.deviceRepo.Update(ctx, device)

	uc.auditRepo.Create(ctx, &domain.AuditLog{
		EventType: domain.AuditEventDeviceSynced,
		Severity:  domain.SeverityLow,
		DeviceID:  &device.ID,
		Action:    "policy_sync",
		Result:    "success",
		Details:   fmt.Sprintf("Synced %d policies to device", len(policies)),
		Hostname:  device.Hostname,
	})

	return device, policies, nil
}

func (uc *DeviceUseCase) GetPolicies(ctx context.Context, id uuid.UUID) ([]domain.Policy, error) {
	device, err := uc.deviceRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return device.Policies, nil
}

func (uc *DeviceUseCase) AssignPolicies(ctx context.Context, deviceID uuid.UUID, policyIDs []uuid.UUID) error {
	return uc.deviceRepo.AssignPolicies(ctx, deviceID, policyIDs)
}

func (uc *DeviceUseCase) GetStats(ctx context.Context) (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	statusCounts, err := uc.deviceRepo.CountByStatus(ctx)
	if err != nil {
		return nil, err
	}
	stats["status_counts"] = statusCounts

	var total int64
	for _, count := range statusCounts {
		total += count
	}
	stats["total"] = total

	return stats, nil
}

func timePtr(t time.Time) *time.Time {
	return &t
}
