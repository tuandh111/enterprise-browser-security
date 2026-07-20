package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/enterprise-browser-security/backend/internal/domain"
	"github.com/go-redis/redis/v8"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AuditRepository struct {
	*BaseRepository
}

func NewAuditRepository(db *gorm.DB, redis *redis.Client) *AuditRepository {
	return &AuditRepository{BaseRepository: NewBaseRepository(db, redis)}
}

func (r *AuditRepository) Create(ctx context.Context, log *domain.AuditLog) error {
	return r.DB.WithContext(ctx).Create(log).Error
}

func (r *AuditRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.AuditLog, error) {
	var log domain.AuditLog
	if err := r.DB.WithContext(ctx).Preload("Device").Preload("User").Preload("Policy").First(&log, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &log, nil
}

func (r *AuditRepository) List(ctx context.Context, offset, limit int, filters map[string]interface{}) ([]domain.AuditLog, int64, error) {
	var logs []domain.AuditLog
	var count int64

	query := r.DB.WithContext(ctx).Model(&domain.AuditLog{}).Preload("Device").Preload("User").Preload("Policy")

	for key, value := range filters {
		if key == "start_date" {
			query = query.Where("timestamp >= ?", value)
		} else if key == "end_date" {
			query = query.Where("timestamp <= ?", value)
		} else if key == "search" {
			search := fmt.Sprintf("%%%s%%", value)
			query = query.Where("url ILIKE ? OR details ILIKE ? OR hostname ILIKE ?", search, search, search)
		} else {
			query = query.Where(fmt.Sprintf("%s = ?", key), value)
		}
	}

	if err := query.Count(&count).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Offset(offset).Limit(limit).Order("timestamp DESC").Find(&logs).Error; err != nil {
		return nil, 0, err
	}

	return logs, count, nil
}

func (r *AuditRepository) GetStats(ctx context.Context, startDate, endDate time.Time) (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	// Total events
	var totalEvents int64
	r.DB.WithContext(ctx).Model(&domain.AuditLog{}).Where("timestamp BETWEEN ? AND ?", startDate, endDate).Count(&totalEvents)
	stats["total_events"] = totalEvents

	// Events by type
	var eventTypes []struct {
		EventType string
		Count     int64
	}
	r.DB.WithContext(ctx).Model(&domain.AuditLog{}).
		Select("event_type, COUNT(*) as count").
		Where("timestamp BETWEEN ? AND ?", startDate, endDate).
		Group("event_type").
		Scan(&eventTypes)
	stats["events_by_type"] = eventTypes

	// Events by severity
	var severities []struct {
		Severity string
		Count    int64
	}
	r.DB.WithContext(ctx).Model(&domain.AuditLog{}).
		Select("severity, COUNT(*) as count").
		Where("timestamp BETWEEN ? AND ?", startDate, endDate).
		Group("severity").
		Scan(&severities)
	stats["events_by_severity"] = severities

	// Top blocked URLs
	var topBlocked []struct {
		URL   string
		Count int64
	}
	r.DB.WithContext(ctx).Model(&domain.AuditLog{}).
		Select("url, COUNT(*) as count").
		Where("event_type = ? AND timestamp BETWEEN ? AND ?", domain.AuditEventURLBlocked, startDate, endDate).
		Group("url").
		Order("count DESC").
		Limit(10).
		Scan(&topBlocked)
	stats["top_blocked_urls"] = topBlocked

	// Top devices
	var topDevices []struct {
		Hostname string
		Count    int64
	}
	r.DB.WithContext(ctx).Model(&domain.AuditLog{}).
		Select("hostname, COUNT(*) as count").
		Where("timestamp BETWEEN ? AND ?", startDate, endDate).
		Group("hostname").
		Order("count DESC").
		Limit(10).
		Scan(&topDevices)
	stats["top_devices"] = topDevices

	return stats, nil
}

func (r *AuditRepository) GetEventsByDevice(ctx context.Context, deviceID uuid.UUID, limit int) ([]domain.AuditLog, error) {
	var logs []domain.AuditLog
	if err := r.DB.WithContext(ctx).
		Where("device_id = ?", deviceID).
		Order("timestamp DESC").
		Limit(limit).
		Find(&logs).Error; err != nil {
		return nil, err
	}
	return logs, nil
}

func (r *AuditRepository) CleanupOldLogs(ctx context.Context, retentionDays int) (int64, error) {
	cutoff := time.Now().UTC().AddDate(0, 0, -retentionDays)
	result := r.DB.WithContext(ctx).Where("timestamp < ?", cutoff).Delete(&domain.AuditLog{})
	return result.RowsAffected, result.Error
}
