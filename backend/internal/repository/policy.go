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

type PolicyRepository struct {
	*BaseRepository
}

func NewPolicyRepository(db *gorm.DB, redis *redis.Client) *PolicyRepository {
	return &PolicyRepository{BaseRepository: NewBaseRepository(db, redis)}
}

func (r *PolicyRepository) Create(ctx context.Context, policy *domain.Policy) error {
	return r.DB.WithContext(ctx).Create(policy).Error
}

func (r *PolicyRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Policy, error) {
	cacheKey := fmt.Sprintf("policy:%s", id.String())

	cached, err := r.CacheGet(ctx, cacheKey)
	if err == nil && cached != "" {
		var policy domain.Policy
		if err := json.Unmarshal([]byte(cached), &policy); err == nil {
			return &policy, nil
		}
	}

	var policy domain.Policy
	if err := r.DB.WithContext(ctx).Preload("URLRules").Preload("FileRules").Preload("Devices").Preload("Departments").First(&policy, "id = ?", id).Error; err != nil {
		return nil, err
	}

	if data, err := json.Marshal(policy); err == nil {
		r.CacheSet(ctx, cacheKey, data, 5*time.Minute)
	}

	return &policy, nil
}

func (r *PolicyRepository) List(ctx context.Context, offset, limit int, filters map[string]interface{}) ([]domain.Policy, int64, error) {
	var policies []domain.Policy
	var count int64

	query := r.DB.WithContext(ctx).Model(&domain.Policy{}).Preload("URLRules").Preload("FileRules")

	for key, value := range filters {
		query = query.Where(fmt.Sprintf("%s = ?", key), value)
	}

	if err := query.Count(&count).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Offset(offset).Limit(limit).Order("priority DESC, created_at DESC").Find(&policies).Error; err != nil {
		return nil, 0, err
	}

	return policies, count, nil
}

func (r *PolicyRepository) Update(ctx context.Context, policy *domain.Policy) error {
	if err := r.DB.WithContext(ctx).Save(policy).Error; err != nil {
		return err
	}
	r.CacheDelete(ctx, fmt.Sprintf("policy:%s", policy.ID.String()))
	r.CacheDeletePattern(ctx, "device:uuid:*")
	return nil
}

func (r *PolicyRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if err := r.DB.WithContext(ctx).Delete(&domain.Policy{}, "id = ?", id).Error; err != nil {
		return err
	}
	r.CacheDelete(ctx, fmt.Sprintf("policy:%s", id.String()))
	r.CacheDeletePattern(ctx, "device:uuid:*")
	return nil
}

func (r *PolicyRepository) GetActivePolicies(ctx context.Context) ([]domain.Policy, error) {
	var policies []domain.Policy
	now := time.Now().UTC()
	if err := r.DB.WithContext(ctx).
		Preload("URLRules").
		Preload("FileRules").
		Where("is_active = ?", true).
		Where("(schedule_start IS NULL OR schedule_start <= ?) AND (schedule_end IS NULL OR schedule_end >= ?)", now, now).
		Order("priority DESC").
		Find(&policies).Error; err != nil {
		return nil, err
	}
	return policies, nil
}

func (r *PolicyRepository) GetPoliciesForDevice(ctx context.Context, deviceID uuid.UUID) ([]domain.Policy, error) {
	var policies []domain.Policy
	if err := r.DB.WithContext(ctx).
		Joins("JOIN device_policies dp ON dp.policy_id = policies.id").
		Where("dp.device_id = ? AND policies.is_active = ?", deviceID, true).
		Preload("URLRules").
		Preload("FileRules").
		Find(&policies).Error; err != nil {
		return nil, err
	}
	return policies, nil
}

func (r *PolicyRepository) GetGlobalPolicies(ctx context.Context) ([]domain.Policy, error) {
	var policies []domain.Policy
	if err := r.DB.WithContext(ctx).
		Where("is_global = ? AND is_active = ?", true, true).
		Preload("URLRules").
		Preload("FileRules").
		Find(&policies).Error; err != nil {
		return nil, err
	}
	return policies, nil
}

func (r *PolicyRepository) AssignToDevice(ctx context.Context, policyID, deviceID uuid.UUID) error {
	return r.DB.WithContext(ctx).Exec(
		"INSERT INTO device_policies (policy_id, device_id) VALUES (?, ?) ON CONFLICT DO NOTHING",
		policyID, deviceID,
	).Error
}

func (r *PolicyRepository) RemoveFromDevice(ctx context.Context, policyID, deviceID uuid.UUID) error {
	return r.DB.WithContext(ctx).Exec(
		"DELETE FROM device_policies WHERE policy_id = ? AND device_id = ?",
		policyID, deviceID,
	).Error
}

func (r *PolicyRepository) AssignToDepartment(ctx context.Context, policyID, deptID uuid.UUID) error {
	return r.DB.WithContext(ctx).Exec(
		"INSERT INTO department_policies (policy_id, department_id) VALUES (?, ?) ON CONFLICT DO NOTHING",
		policyID, deptID,
	).Error
}
