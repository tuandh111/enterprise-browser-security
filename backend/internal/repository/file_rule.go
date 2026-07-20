package repository

import (
	"context"
	"fmt"

	"github.com/enterprise-browser-security/backend/internal/domain"
	"github.com/go-redis/redis/v8"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type FileRuleRepository struct {
	*BaseRepository
}

func NewFileRuleRepository(db *gorm.DB, redis *redis.Client) *FileRuleRepository {
	return &FileRuleRepository{BaseRepository: NewBaseRepository(db, redis)}
}

func (r *FileRuleRepository) Create(ctx context.Context, rule *domain.FileRule) error {
	return r.DB.WithContext(ctx).Create(rule).Error
}

func (r *FileRuleRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.FileRule, error) {
	var rule domain.FileRule
	if err := r.DB.WithContext(ctx).First(&rule, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &rule, nil
}

func (r *FileRuleRepository) ListByPolicy(ctx context.Context, policyID uuid.UUID) ([]domain.FileRule, error) {
	var rules []domain.FileRule
	if err := r.DB.WithContext(ctx).Where("policy_id = ?", policyID).Find(&rules).Error; err != nil {
		return nil, err
	}
	return rules, nil
}

func (r *FileRuleRepository) Update(ctx context.Context, rule *domain.FileRule) error {
	if err := r.DB.WithContext(ctx).Save(rule).Error; err != nil {
		return err
	}
	r.CacheDelete(ctx, fmt.Sprintf("policy:%s", rule.PolicyID.String()))
	return nil
}

func (r *FileRuleRepository) Delete(ctx context.Context, id uuid.UUID) error {
	var rule domain.FileRule
	if err := r.DB.WithContext(ctx).First(&rule, "id = ?", id).Error; err != nil {
		return err
	}
	if err := r.DB.WithContext(ctx).Delete(&rule).Error; err != nil {
		return err
	}
	r.CacheDelete(ctx, fmt.Sprintf("policy:%s", rule.PolicyID.String()))
	return nil
}

func (r *FileRuleRepository) GetActiveRules(ctx context.Context) ([]domain.FileRule, error) {
	var rules []domain.FileRule
	if err := r.DB.WithContext(ctx).
		Joins("JOIN policies ON policies.id = file_rules.policy_id").
		Where("file_rules.is_active = ? AND policies.is_active = ?", true, true).
		Find(&rules).Error; err != nil {
		return nil, err
	}
	return rules, nil
}
