package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/enterprise-browser-security/backend/internal/domain"
	"github.com/go-redis/redis/v8"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type DeviceRepository struct {
	*BaseRepository
}

func NewDeviceRepository(db *gorm.DB, redis *redis.Client) *DeviceRepository {
	return &DeviceRepository{BaseRepository: NewBaseRepository(db, redis)}
}

func (r *DeviceRepository) Create(ctx context.Context, device *domain.Device) error {
	return r.DB.WithContext(ctx).Create(device).Error
}

func (r *DeviceRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Device, error) {
	var device domain.Device
	if err := r.DB.WithContext(ctx).Preload("Department").Preload("User").Preload("Policies").First(&device, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &device, nil
}

func (r *DeviceRepository) GetByUUID(ctx context.Context, deviceUUID string) (*domain.Device, error) {
	cacheKey := fmt.Sprintf("device:uuid:%s", deviceUUID)

	cached, err := r.CacheGet(ctx, cacheKey)
	if err == nil && cached != "" {
		var device domain.Device
		if err := json.Unmarshal([]byte(cached), &device); err == nil {
			return &device, nil
		}
	}

	var device domain.Device
	if err := r.DB.WithContext(ctx).Preload("Department").Preload("User").Preload("Policies.URLRules").Preload("Policies.FileRules").First(&device, "device_uuid = ?", deviceUUID).Error; err != nil {
		return nil, err
	}

	if data, err := json.Marshal(device); err == nil {
		r.CacheSet(ctx, cacheKey, data, 5*time.Minute)
	}

	return &device, nil
}

func (r *DeviceRepository) List(ctx context.Context, offset, limit int, filters map[string]interface{}) ([]domain.Device, int64, error) {
	var devices []domain.Device
	var count int64

	query := r.DB.WithContext(ctx).Model(&domain.Device{}).Preload("Department").Preload("User")

	for key, value := range filters {
		query = query.Where(fmt.Sprintf("%s = ?", key), value)
	}

	if err := query.Count(&count).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Offset(offset).Limit(limit).Order("last_seen_at DESC NULLS LAST").Find(&devices).Error; err != nil {
		return nil, 0, err
	}

	return devices, count, nil
}

func (r *DeviceRepository) Update(ctx context.Context, device *domain.Device) error {
	if err := r.DB.WithContext(ctx).Save(device).Error; err != nil {
		return err
	}
	r.CacheDelete(ctx, fmt.Sprintf("device:uuid:%s", device.DeviceUUID))
	return nil
}

func (r *DeviceRepository) UpdateLastSeen(ctx context.Context, id uuid.UUID, ip string) error {
	now := time.Now().UTC()
	return r.DB.WithContext(ctx).Model(&domain.Device{}).Where("id = ?", id).Updates(map[string]interface{}{
		"last_seen_at": now,
		"ip_address":   ip,
	}).Error
}

func (r *DeviceRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.DeviceStatus) error {
	return r.DB.WithContext(ctx).Model(&domain.Device{}).Where("id = ?", id).Update("status", status).Error
}

func (r *DeviceRepository) UpdateOfflinePolicy(ctx context.Context, id uuid.UUID, policy []byte) error {
	return r.DB.WithContext(ctx).Model(&domain.Device{}).Where("id = ?", id).Update("offline_policy", policy).Error
}

func (r *DeviceRepository) Delete(ctx context.Context, id uuid.UUID) error {
	var device domain.Device
	if err := r.DB.WithContext(ctx).First(&device, "id = ?", id).Error; err != nil {
		return err
	}
	if err := r.DB.WithContext(ctx).Delete(&device).Error; err != nil {
		return err
	}
	r.CacheDelete(ctx, fmt.Sprintf("device:uuid:%s", device.DeviceUUID))
	return nil
}

func (r *DeviceRepository) GetByDepartment(ctx context.Context, deptID uuid.UUID) ([]domain.Device, error) {
	var devices []domain.Device
	if err := r.DB.WithContext(ctx).Where("department_id = ?", deptID).Find(&devices).Error; err != nil {
		return nil, err
	}
	return devices, nil
}

func (r *DeviceRepository) GetByUser(ctx context.Context, userID uuid.UUID) ([]domain.Device, error) {
	var devices []domain.Device
	if err := r.DB.WithContext(ctx).Where("user_id = ?", userID).Find(&devices).Error; err != nil {
		return nil, err
	}
	return devices, nil
}

func (r *DeviceRepository) GetStaleDevices(ctx context.Context, threshold time.Time) ([]domain.Device, error) {
	var devices []domain.Device
	if err := r.DB.WithContext(ctx).Where("last_seen_at < ? OR last_seen_at IS NULL", threshold).Find(&devices).Error; err != nil {
		return nil, err
	}
	return devices, nil
}

func (r *DeviceRepository) AssignPolicies(ctx context.Context, deviceID uuid.UUID, policyIDs []uuid.UUID) error {
	return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&domain.Device{ID: deviceID}).Association("Policies").Clear(); err != nil {
			return err
		}
		for _, pid := range policyIDs {
			if err := tx.Model(&domain.Device{ID: deviceID}).Association("Policies").Append(&domain.Policy{ID: pid}); err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *DeviceRepository) CountByStatus(ctx context.Context) (map[string]int64, error) {
	var results []struct {
		Status string
		Count  int64
	}
	if err := r.DB.WithContext(ctx).Model(&domain.Device{}).Select("status, COUNT(*) as count").Group("status").Scan(&results).Error; err != nil {
		return nil, err
	}

	counts := make(map[string]int64)
	for _, r := range results {
		counts[r.Status] = r.Count
	}
	return counts, nil
}
