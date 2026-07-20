package usecase

import (
	"context"
	"time"
)

type ReportUseCase struct {
	auditRepo  AuditRepository
	deviceRepo DeviceRepository
	userRepo   UserRepository
}

func NewReportUseCase(auditRepo AuditRepository, deviceRepo DeviceRepository, userRepo UserRepository) *ReportUseCase {
	return &ReportUseCase{
		auditRepo:  auditRepo,
		deviceRepo: deviceRepo,
		userRepo:   userRepo,
	}
}

func (uc *ReportUseCase) Dashboard(ctx context.Context) (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	// Device stats
	deviceStats, err := uc.deviceRepo.CountByStatus(ctx)
	if err != nil {
		return nil, err
	}
	stats["device_stats"] = deviceStats

	// Recent audit events
	recentEvents, _, err := uc.auditRepo.List(ctx, 0, 10, map[string]interface{}{})
	if err != nil {
		return nil, err
	}
	stats["recent_events"] = recentEvents

	// Audit stats for last 24 hours
	endDate := time.Now().UTC()
	startDate := endDate.Add(-24 * time.Hour)
	auditStats, err := uc.auditRepo.GetStats(ctx, startDate, endDate)
	if err != nil {
		return nil, err
	}
	stats["audit_24h"] = auditStats

	return stats, nil
}

func (uc *ReportUseCase) DeviceReport(ctx context.Context, startDate, endDate time.Time) (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	deviceStats, err := uc.deviceRepo.CountByStatus(ctx)
	if err != nil {
		return nil, err
	}
	stats["device_status"] = deviceStats

	// Stale devices
	staleThreshold := time.Now().UTC().Add(-7 * 24 * time.Hour)
	staleDevices, err := uc.deviceRepo.GetStaleDevices(ctx, staleThreshold)
	if err != nil {
		return nil, err
	}
	stats["stale_devices"] = staleDevices
	stats["stale_count"] = len(staleDevices)

	return stats, nil
}

func (uc *ReportUseCase) PolicyReport(ctx context.Context) (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	// Policy effectiveness
	endDate := time.Now().UTC()
	startDate := endDate.AddDate(0, 0, -30)
	auditStats, err := uc.auditRepo.GetStats(ctx, startDate, endDate)
	if err != nil {
		return nil, err
	}
	stats["policy_effectiveness"] = auditStats

	return stats, nil
}

func (uc *ReportUseCase) SecurityReport(ctx context.Context, startDate, endDate time.Time) (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	auditStats, err := uc.auditRepo.GetStats(ctx, startDate, endDate)
	if err != nil {
		return nil, err
	}
	stats["security_events"] = auditStats

	return stats, nil
}

func (uc *ReportUseCase) ComplianceReport(ctx context.Context) (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	deviceStats, err := uc.deviceRepo.CountByStatus(ctx)
	if err != nil {
		return nil, err
	}
	stats["device_compliance"] = deviceStats

	return stats, nil
}
