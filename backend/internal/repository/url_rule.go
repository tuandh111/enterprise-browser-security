package repository

import (
	"context"
	"fmt"

	"github.com/enterprise-browser-security/backend/internal/domain"
	"github.com/go-redis/redis/v8"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type URLRuleRepository struct {
	*BaseRepository
}

func NewURLRuleRepository(db *gorm.DB, redis *redis.Client) *URLRuleRepository {
	return &URLRuleRepository{BaseRepository: NewBaseRepository(db, redis)}
}

func (r *URLRuleRepository) Create(ctx context.Context, rule *domain.URLRule) error {
	return r.DB.WithContext(ctx).Create(rule).Error
}

func (r *URLRuleRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.URLRule, error) {
	var rule domain.URLRule
	if err := r.DB.WithContext(ctx).First(&rule, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &rule, nil
}

func (r *URLRuleRepository) ListByPolicy(ctx context.Context, policyID uuid.UUID) ([]domain.URLRule, error) {
	var rules []domain.URLRule
	if err := r.DB.WithContext(ctx).Where("policy_id = ?", policyID).Order("priority DESC").Find(&rules).Error; err != nil {
		return nil, err
	}
	return rules, nil
}

func (r *URLRuleRepository) Update(ctx context.Context, rule *domain.URLRule) error {
	if err := r.DB.WithContext(ctx).Save(rule).Error; err != nil {
		return err
	}
	r.CacheDelete(ctx, fmt.Sprintf("policy:%s", rule.PolicyID.String()))
	return nil
}

func (r *URLRuleRepository) Delete(ctx context.Context, id uuid.UUID) error {
	var rule domain.URLRule
	if err := r.DB.WithContext(ctx).First(&rule, "id = ?", id).Error; err != nil {
		return err
	}
	if err := r.DB.WithContext(ctx).Delete(&rule).Error; err != nil {
		return err
	}
	r.CacheDelete(ctx, fmt.Sprintf("policy:%s", rule.PolicyID.String()))
	return nil
}

func (r *URLRuleRepository) GetActiveRules(ctx context.Context) ([]domain.URLRule, error) {
	var rules []domain.URLRule
	if err := r.DB.WithContext(ctx).
		Joins("JOIN policies ON policies.id = url_rules.policy_id").
		Where("url_rules.is_active = ? AND policies.is_active = ?", true, true).
		Order("policies.priority DESC, url_rules.priority DESC").
		Find(&rules).Error; err != nil {
		return nil, err
	}
	return rules, nil
}
