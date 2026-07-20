package usecase

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/enterprise-browser-security/backend/internal/domain"
	"github.com/google/uuid"
)

type PolicyUseCase struct {
	policyRepo    PolicyRepository
	urlRuleRepo   URLRuleRepository
	fileRuleRepo  FileRuleRepository
	deviceRepo    DeviceRepository
	auditRepo     AuditRepository
}

func NewPolicyUseCase(policyRepo PolicyRepository, urlRuleRepo URLRuleRepository, fileRuleRepo FileRuleRepository, deviceRepo DeviceRepository, auditRepo AuditRepository) *PolicyUseCase {
	return &PolicyUseCase{
		policyRepo:   policyRepo,
		urlRuleRepo:  urlRuleRepo,
		fileRuleRepo: fileRuleRepo,
		deviceRepo:   deviceRepo,
		auditRepo:    auditRepo,
	}
}

type CreatePolicyRequest struct {
	Name         string     `json:"name" validate:"required"`
	Description  string     `json:"description"`
	Priority     int        `json:"priority"`
	IsGlobal     bool       `json:"is_global"`
	DepartmentID *uuid.UUID `json:"department_id"`
	ADGroups     []string   `json:"ad_groups"`
	ScheduleStart *time.Time `json:"schedule_start"`
	ScheduleEnd  *time.Time `json:"schedule_end"`
	CreatedBy    uuid.UUID  `json:"-"`
}

type UpdatePolicyRequest struct {
	Name         string     `json:"name"`
	Description  string     `json:"description"`
	Priority     int        `json:"priority"`
	IsActive     *bool      `json:"is_active"`
	IsGlobal     *bool      `json:"is_global"`
	DepartmentID *uuid.UUID `json:"department_id"`
	ADGroups     []string   `json:"ad_groups"`
	ScheduleStart *time.Time `json:"schedule_start"`
	ScheduleEnd  *time.Time `json:"schedule_end"`
}

type CreateURLRuleRequest struct {
	PolicyID     uuid.UUID         `json:"policy_id" validate:"required"`
	RuleType     domain.URLRuleType `json:"rule_type" validate:"required"`
	Pattern      string            `json:"pattern" validate:"required"`
	Action       domain.RuleAction  `json:"action" validate:"required"`
	Category     string            `json:"category"`
	Description  string            `json:"description"`
	IsRegex      bool              `json:"is_regex"`
	IsWildcard   bool              `json:"is_wildcard"`
	Priority     int               `json:"priority"`
	LogLevel     domain.LogLevel    `json:"log_level"`
	BlockMessage string            `json:"block_message"`
}

type CreateFileRuleRequest struct {
	PolicyID       uuid.UUID          `json:"policy_id" validate:"required"`
	RuleType       domain.FileRuleType `json:"rule_type" validate:"required"`
	Action         domain.RuleAction   `json:"action" validate:"required"`
	FileExtensions []string           `json:"file_extensions"`
	MimeTypes      []string           `json:"mime_types"`
	MaxFileSize    int64              `json:"max_file_size"`
	URLPattern     string             `json:"url_pattern"`
	IsRegex        bool               `json:"is_regex"`
	Description    string             `json:"description"`
	BlockMessage   string             `json:"block_message"`
}

func (uc *PolicyUseCase) Create(ctx context.Context, req CreatePolicyRequest) (*domain.Policy, error) {
	policy := &domain.Policy{
		Name:          req.Name,
		Description:   req.Description,
		Priority:      req.Priority,
		IsGlobal:      req.IsGlobal,
		DepartmentID:  req.DepartmentID,
		ADGroups:      req.ADGroups,
		ScheduleStart: req.ScheduleStart,
		ScheduleEnd:   req.ScheduleEnd,
		CreatedBy:     req.CreatedBy,
		IsActive:      true,
	}

	if err := uc.policyRepo.Create(ctx, policy); err != nil {
		return nil, fmt.Errorf("failed to create policy: %w", err)
	}

	uc.auditRepo.Create(ctx, &domain.AuditLog{
		EventType: domain.AuditEventPolicyChanged,
		Severity:  domain.SeverityMedium,
		PolicyID:  &policy.ID,
		Action:    "policy_created",
		Result:    "success",
		Details:   fmt.Sprintf("Policy '%s' created", req.Name),
	})

	return policy, nil
}

func (uc *PolicyUseCase) GetByID(ctx context.Context, id uuid.UUID) (*domain.Policy, error) {
	return uc.policyRepo.GetByID(ctx, id)
}

func (uc *PolicyUseCase) List(ctx context.Context, offset, limit int, filters map[string]interface{}) ([]domain.Policy, int64, error) {
	return uc.policyRepo.List(ctx, offset, limit, filters)
}

func (uc *PolicyUseCase) Update(ctx context.Context, id uuid.UUID, req UpdatePolicyRequest) (*domain.Policy, error) {
	policy, err := uc.policyRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("policy not found: %w", err)
	}

	if req.Name != "" {
		policy.Name = req.Name
	}
	if req.Description != "" {
		policy.Description = req.Description
	}
	if req.Priority != 0 || req.Priority == 0 {
		policy.Priority = req.Priority
	}
	if req.IsActive != nil {
		policy.IsActive = *req.IsActive
	}
	if req.IsGlobal != nil {
		policy.IsGlobal = *req.IsGlobal
	}
	if req.DepartmentID != nil {
		policy.DepartmentID = req.DepartmentID
	}
	if req.ADGroups != nil {
		policy.ADGroups = req.ADGroups
	}
	if req.ScheduleStart != nil {
		policy.ScheduleStart = req.ScheduleStart
	}
	if req.ScheduleEnd != nil {
		policy.ScheduleEnd = req.ScheduleEnd
	}

	if err := uc.policyRepo.Update(ctx, policy); err != nil {
		return nil, fmt.Errorf("failed to update policy: %w", err)
	}

	uc.auditRepo.Create(ctx, &domain.AuditLog{
		EventType: domain.AuditEventPolicyChanged,
		Severity:  domain.SeverityMedium,
		PolicyID:  &policy.ID,
		Action:    "policy_updated",
		Result:    "success",
		Details:   fmt.Sprintf("Policy '%s' updated", policy.Name),
	})

	return policy, nil
}

func (uc *PolicyUseCase) Delete(ctx context.Context, id uuid.UUID) error {
	policy, err := uc.policyRepo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("policy not found: %w", err)
	}

	if err := uc.policyRepo.Delete(ctx, id); err != nil {
		return err
	}

	uc.auditRepo.Create(ctx, &domain.AuditLog{
		EventType: domain.AuditEventPolicyChanged,
		Severity:  domain.SeverityMedium,
		PolicyID:  &policy.ID,
		Action:    "policy_deleted",
		Result:    "success",
		Details:   fmt.Sprintf("Policy '%s' deleted", policy.Name),
	})

	return nil
}

func (uc *PolicyUseCase) Activate(ctx context.Context, id uuid.UUID) error {
	policy, err := uc.policyRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	policy.IsActive = true
	return uc.policyRepo.Update(ctx, policy)
}

func (uc *PolicyUseCase) Deactivate(ctx context.Context, id uuid.UUID) error {
	policy, err := uc.policyRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	policy.IsActive = false
	return uc.policyRepo.Update(ctx, policy)
}

func (uc *PolicyUseCase) AssignToDevice(ctx context.Context, policyID, deviceID uuid.UUID) error {
	return uc.policyRepo.AssignToDevice(ctx, policyID, deviceID)
}

func (uc *PolicyUseCase) RemoveFromDevice(ctx context.Context, policyID, deviceID uuid.UUID) error {
	return uc.policyRepo.RemoveFromDevice(ctx, policyID, deviceID)
}

func (uc *PolicyUseCase) AssignToDepartment(ctx context.Context, policyID, deptID uuid.UUID) error {
	return uc.policyRepo.AssignToDepartment(ctx, policyID, deptID)
}

// URL Rules
func (uc *PolicyUseCase) CreateURLRule(ctx context.Context, req CreateURLRuleRequest) (*domain.URLRule, error) {
	rule := &domain.URLRule{
		PolicyID:     req.PolicyID,
		RuleType:     req.RuleType,
		Pattern:      req.Pattern,
		Action:       req.Action,
		Category:     req.Category,
		Description:  req.Description,
		IsRegex:      req.IsRegex,
		IsWildcard:   req.IsWildcard,
		Priority:     req.Priority,
		LogLevel:     req.LogLevel,
		BlockMessage: req.BlockMessage,
		IsActive:     true,
	}

	if err := uc.urlRuleRepo.Create(ctx, rule); err != nil {
		return nil, fmt.Errorf("failed to create URL rule: %w", err)
	}

	uc.auditRepo.Create(ctx, &domain.AuditLog{
		EventType: domain.AuditEventPolicyChanged,
		Severity:  domain.SeverityLow,
		Action:    "url_rule_created",
		Result:    "success",
		Details:   fmt.Sprintf("URL rule created for policy %s", req.PolicyID),
	})

	return rule, nil
}

func (uc *PolicyUseCase) GetURLRule(ctx context.Context, id uuid.UUID) (*domain.URLRule, error) {
	return uc.urlRuleRepo.GetByID(ctx, id)
}

func (uc *PolicyUseCase) ListURLRules(ctx context.Context, policyID uuid.UUID) ([]domain.URLRule, error) {
	return uc.urlRuleRepo.ListByPolicy(ctx, policyID)
}

func (uc *PolicyUseCase) UpdateURLRule(ctx context.Context, id uuid.UUID, req CreateURLRuleRequest) (*domain.URLRule, error) {
	rule, err := uc.urlRuleRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	rule.RuleType = req.RuleType
	rule.Pattern = req.Pattern
	rule.Action = req.Action
	rule.Category = req.Category
	rule.Description = req.Description
	rule.IsRegex = req.IsRegex
	rule.IsWildcard = req.IsWildcard
	rule.Priority = req.Priority
	rule.LogLevel = req.LogLevel
	rule.BlockMessage = req.BlockMessage

	if err := uc.urlRuleRepo.Update(ctx, rule); err != nil {
		return nil, err
	}
	return rule, nil
}

func (uc *PolicyUseCase) DeleteURLRule(ctx context.Context, id uuid.UUID) error {
	return uc.urlRuleRepo.Delete(ctx, id)
}

// File Rules
func (uc *PolicyUseCase) CreateFileRule(ctx context.Context, req CreateFileRuleRequest) (*domain.FileRule, error) {
	rule := &domain.FileRule{
		PolicyID:       req.PolicyID,
		RuleType:       req.RuleType,
		Action:         req.Action,
		FileExtensions: req.FileExtensions,
		MimeTypes:      req.MimeTypes,
		MaxFileSize:    req.MaxFileSize,
		URLPattern:     req.URLPattern,
		IsRegex:        req.IsRegex,
		Description:    req.Description,
		BlockMessage:   req.BlockMessage,
		IsActive:       true,
	}

	if err := uc.fileRuleRepo.Create(ctx, rule); err != nil {
		return nil, fmt.Errorf("failed to create file rule: %w", err)
	}

	uc.auditRepo.Create(ctx, &domain.AuditLog{
		EventType: domain.AuditEventPolicyChanged,
		Severity:  domain.SeverityLow,
		Action:    "file_rule_created",
		Result:    "success",
		Details:   fmt.Sprintf("File rule created for policy %s", req.PolicyID),
	})

	return rule, nil
}

func (uc *PolicyUseCase) GetFileRule(ctx context.Context, id uuid.UUID) (*domain.FileRule, error) {
	return uc.fileRuleRepo.GetByID(ctx, id)
}

func (uc *PolicyUseCase) ListFileRules(ctx context.Context, policyID uuid.UUID) ([]domain.FileRule, error) {
	return uc.fileRuleRepo.ListByPolicy(ctx, policyID)
}

func (uc *PolicyUseCase) UpdateFileRule(ctx context.Context, id uuid.UUID, req CreateFileRuleRequest) (*domain.FileRule, error) {
	rule, err := uc.fileRuleRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	rule.RuleType = req.RuleType
	rule.Action = req.Action
	rule.FileExtensions = req.FileExtensions
	rule.MimeTypes = req.MimeTypes
	rule.MaxFileSize = req.MaxFileSize
	rule.URLPattern = req.URLPattern
	rule.IsRegex = req.IsRegex
	rule.Description = req.Description
	rule.BlockMessage = req.BlockMessage

	if err := uc.fileRuleRepo.Update(ctx, rule); err != nil {
		return nil, err
	}
	return rule, nil
}

func (uc *PolicyUseCase) DeleteFileRule(ctx context.Context, id uuid.UUID) error {
	return uc.fileRuleRepo.Delete(ctx, id)
}

// URL Validation
func (uc *PolicyUseCase) ValidateURL(ctx context.Context, url string, deviceID uuid.UUID) (*URLValidationResult, error) {
	device, err := uc.deviceRepo.GetByID(ctx, deviceID)
	if err != nil {
		return nil, err
	}

	policies, err := uc.policyRepo.GetPoliciesForDevice(ctx, device.ID)
	if err != nil {
		return nil, err
	}

	globalPolicies, err := uc.policyRepo.GetGlobalPolicies(ctx)
	if err != nil {
		return nil, err
	}
	policies = append(policies, globalPolicies...)

	result := &URLValidationResult{
		Allowed: true,
		Action:  string(domain.RuleActionAllow),
	}

	for _, policy := range policies {
		if !policy.IsActive {
			continue
		}
		if policy.ScheduleStart != nil && policy.ScheduleStart.After(time.Now().UTC()) {
			continue
		}
		if policy.ScheduleEnd != nil && policy.ScheduleEnd.Before(time.Now().UTC()) {
			continue
		}

		for _, rule := range policy.URLRules {
			if !rule.IsActive {
				continue
			}

			matched := false
			if rule.IsRegex {
				re, err := regexp.Compile(rule.Pattern)
				if err == nil && re.MatchString(url) {
					matched = true
				}
			} else if rule.IsWildcard {
				matched = matchWildcard(url, rule.Pattern)
			} else {
				matched = strings.Contains(url, rule.Pattern) || url == rule.Pattern
			}

			if matched {
				result.Allowed = rule.Action == domain.RuleActionAllow
				result.Action = string(rule.Action)
				result.PolicyID = policy.ID
				result.RuleID = rule.ID
				result.Message = rule.BlockMessage
				result.Category = rule.Category

				if rule.Action == domain.RuleActionBlock {
					return result, nil
				}
			}
		}
	}

	return result, nil
}

type URLValidationResult struct {
	Allowed  bool      `json:"allowed"`
	Action   string    `json:"action"`
	PolicyID uuid.UUID `json:"policy_id,omitempty"`
	RuleID   uuid.UUID `json:"rule_id,omitempty"`
	Message  string    `json:"message,omitempty"`
	Category string    `json:"category,omitempty"`
}

func matchWildcard(url, pattern string) bool {
	// Simple wildcard matching: * matches any sequence, ? matches single char
	pattern = regexp.QuoteMeta(pattern)
	pattern = strings.ReplaceAll(pattern, `\*`, `.*`)
	pattern = strings.ReplaceAll(pattern, `\?`, `.`)
	pattern = "^" + pattern + "$"

	re, err := regexp.Compile(pattern)
	if err != nil {
		return false
	}
	return re.MatchString(url)
}
