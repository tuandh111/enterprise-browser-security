package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/enterprise-browser-security/backend/internal/domain"
)

type ExtensionUseCase struct {
	deviceRepo   DeviceRepository
	policyRepo   PolicyRepository
	urlRuleRepo  URLRuleRepository
	fileRuleRepo FileRuleRepository
	auditRepo    AuditRepository
}

func NewExtensionUseCase(deviceRepo DeviceRepository, policyRepo PolicyRepository, urlRuleRepo URLRuleRepository, fileRuleRepo FileRuleRepository, auditRepo AuditRepository) *ExtensionUseCase {
	return &ExtensionUseCase{
		deviceRepo:   deviceRepo,
		policyRepo:   policyRepo,
		urlRuleRepo:  urlRuleRepo,
		fileRuleRepo: fileRuleRepo,
		auditRepo:    auditRepo,
	}
}

type ValidateURLRequest struct {
	DeviceUUID string `json:"device_uuid" validate:"required"`
	URL        string `json:"url" validate:"required,url"`
	TabURL     string `json:"tab_url"`
	Hostname   string `json:"hostname"`
	Username   string `json:"username"`
}

type ValidateURLResponse struct {
	Allowed  bool   `json:"allowed"`
	Action   string `json:"action"`
	Message  string `json:"message,omitempty"`
	Category string `json:"category,omitempty"`
	PolicyID string `json:"policy_id,omitempty"`
	RuleID   string `json:"rule_id,omitempty"`
}

type ValidateFileRequest struct {
	DeviceUUID string `json:"device_uuid" validate:"required"`
	URL        string `json:"url" validate:"required"`
	FileName   string `json:"file_name" validate:"required"`
	FileSize   int64  `json:"file_size"`
	FileType   string `json:"file_type"`
	Operation  string `json:"operation" validate:"required,oneof=upload download"`
}

type ValidateFileResponse struct {
	Allowed bool   `json:"allowed"`
	Action  string `json:"action"`
	Message string `json:"message,omitempty"`
	RuleID  string `json:"rule_id,omitempty"`
}

func (uc *ExtensionUseCase) ValidateURL(ctx context.Context, req ValidateURLRequest) (*ValidateURLResponse, error) {
	device, err := uc.deviceRepo.GetByUUID(ctx, req.DeviceUUID)
	if err != nil {
		return nil, fmt.Errorf("device not found: %w", err)
	}

	if device.Status == domain.DeviceStatusBlocked {
		return &ValidateURLResponse{
			Allowed: false,
			Action:  string(domain.RuleActionBlock),
			Message: "Device is blocked by administrator",
		}, nil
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

	result := &ValidateURLResponse{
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

			matched := matchURL(req.URL, rule.Pattern, rule.IsRegex, rule.IsWildcard)
			if matched {
				result.Allowed = rule.Action == domain.RuleActionAllow
				result.Action = string(rule.Action)
				result.PolicyID = policy.ID.String()
				result.RuleID = rule.ID.String()
				result.Message = rule.BlockMessage
				result.Category = rule.Category

				if rule.Action == domain.RuleActionBlock {
					// Log blocked URL
					uc.auditRepo.Create(ctx, &domain.AuditLog{
						EventType: domain.AuditEventURLBlocked,
						Severity:  domain.SeverityHigh,
						DeviceID:  &device.ID,
						PolicyID:  &policy.ID,
						URL:       req.URL,
						Action:    string(rule.Action),
						Result:    "blocked",
						Details:   fmt.Sprintf("URL blocked by rule: %s", rule.Description),
						Hostname:  req.Hostname,
						Username:  req.Username,
					})
					return result, nil
				}
			}
		}
	}

	return result, nil
}

func (uc *ExtensionUseCase) ValidateFile(ctx context.Context, req ValidateFileRequest) (*ValidateFileResponse, error) {
	device, err := uc.deviceRepo.GetByUUID(ctx, req.DeviceUUID)
	if err != nil {
		return nil, fmt.Errorf("device not found: %w", err)
	}

	if device.Status == domain.DeviceStatusBlocked {
		return &ValidateFileResponse{
			Allowed: false,
			Action:  string(domain.RuleActionBlock),
			Message: "Device is blocked by administrator",
		}, nil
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

	result := &ValidateFileResponse{
		Allowed: true,
		Action:  string(domain.RuleActionAllow),
	}

	fileExt := strings.ToLower(getFileExtension(req.FileName))

	for _, policy := range policies {
		if !policy.IsActive {
			continue
		}

		for _, rule := range policy.FileRules {
			if !rule.IsActive {
				continue
			}

			// Check operation type match
			if rule.RuleType == domain.FileRuleTypeUpload && req.Operation != "upload" {
				continue
			}
			if rule.RuleType == domain.FileRuleTypeDownload && req.Operation != "download" {
				continue
			}

			// Check URL pattern if specified
			if rule.URLPattern != "" {
				if rule.IsRegex {
					if !matchRegex(req.URL, rule.URLPattern) {
						continue
					}
				} else {
					if !strings.Contains(req.URL, rule.URLPattern) {
						continue
					}
				}
			}

			// Check file extension
			if len(rule.FileExtensions) > 0 {
				extMatched := false
				for _, ext := range rule.FileExtensions {
					if strings.EqualFold(ext, fileExt) || strings.EqualFold(ext, "."+fileExt) {
						extMatched = true
						break
					}
				}
				if !extMatched {
					continue
				}
			}

			// Check MIME type
			if len(rule.MimeTypes) > 0 && req.FileType != "" {
				mimeMatched := false
				for _, mime := range rule.MimeTypes {
					if strings.EqualFold(mime, req.FileType) {
						mimeMatched = true
						break
					}
				}
				if !mimeMatched {
					continue
				}
			}

			// Check file size
			if rule.MaxFileSize > 0 && req.FileSize > rule.MaxFileSize {
				result.Allowed = false
				result.Action = string(domain.RuleActionBlock)
				result.Message = fmt.Sprintf("File size exceeds maximum allowed size of %d bytes", rule.MaxFileSize)
				result.RuleID = rule.ID.String()
				return result, nil
			}

			result.Allowed = rule.Action == domain.RuleActionAllow
			result.Action = string(rule.Action)
			result.RuleID = rule.ID.String()
			result.Message = rule.BlockMessage

			if rule.Action == domain.RuleActionBlock {
				var eventType domain.AuditEventType
				if req.Operation == "upload" {
					eventType = domain.AuditEventFileUploadBlocked
				} else {
					eventType = domain.AuditEventFileDownloadBlocked
				}

				uc.auditRepo.Create(ctx, &domain.AuditLog{
					EventType: eventType,
					Severity:  domain.SeverityHigh,
					DeviceID:  &device.ID,
					PolicyID:  &policy.ID,
					URL:       req.URL,
					Action:    string(rule.Action),
					Result:    "blocked",
					Details:   fmt.Sprintf("File %s blocked: %s", req.Operation, req.FileName),
					FileName:  req.FileName,
					FileSize:  req.FileSize,
					FileType:  req.FileType,
					Hostname:  device.Hostname,
					Username:  device.Username,
				})
				return result, nil
			}
		}
	}

	return result, nil
}

func (uc *ExtensionUseCase) GetOfflinePolicy(ctx context.Context, deviceUUID string) ([]byte, error) {
	device, err := uc.deviceRepo.GetByUUID(ctx, deviceUUID)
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

	offlinePolicy := struct {
		DeviceID    string          `json:"device_id"`
		DeviceUUID  string          `json:"device_uuid"`
		Policies    []domain.Policy `json:"policies"`
		GeneratedAt time.Time       `json:"generated_at"`
		ExpiresAt   time.Time       `json:"expires_at"`
	}{
		DeviceID:    device.ID.String(),
		DeviceUUID:  deviceUUID,
		Policies:    policies,
		GeneratedAt: time.Now().UTC(),
		ExpiresAt:   time.Now().UTC().Add(24 * time.Hour),
	}

	return json.Marshal(offlinePolicy)
}

func matchURL(url, pattern string, isRegex, isWildcard bool) bool {
	if isRegex {
		return matchRegex(url, pattern)
	}
	if isWildcard {
		return matchWildcard(url, pattern)
	}
	return strings.Contains(url, pattern) || url == pattern
}

func matchRegex(s, pattern string) bool {
	// Simple regex matching - in production use proper regex compilation and caching
	return strings.Contains(s, pattern)
}

func getFileExtension(filename string) string {
	parts := strings.Split(filename, ".")
	if len(parts) > 1 {
		return parts[len(parts)-1]
	}
	return ""
}
