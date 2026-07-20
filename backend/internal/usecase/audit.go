package usecase

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/enterprise-browser-security/backend/internal/domain"
	"github.com/google/uuid"
)

type AuditUseCase struct {
	auditRepo AuditRepository
}

func NewAuditUseCase(auditRepo AuditRepository) *AuditUseCase {
	return &AuditUseCase{auditRepo: auditRepo}
}

func (uc *AuditUseCase) Create(ctx context.Context, log *domain.AuditLog) error {
	return uc.auditRepo.Create(ctx, log)
}

func (uc *AuditUseCase) GetByID(ctx context.Context, id uuid.UUID) (*domain.AuditLog, error) {
	return uc.auditRepo.GetByID(ctx, id)
}

func (uc *AuditUseCase) List(ctx context.Context, offset, limit int, filters map[string]interface{}) ([]domain.AuditLog, int64, error) {
	return uc.auditRepo.List(ctx, offset, limit, filters)
}

func (uc *AuditUseCase) GetStats(ctx context.Context, days int) (map[string]interface{}, error) {
	endDate := time.Now().UTC()
	startDate := endDate.AddDate(0, 0, -days)
	return uc.auditRepo.GetStats(ctx, startDate, endDate)
}

func (uc *AuditUseCase) Export(ctx context.Context, format string, filters map[string]interface{}) ([]byte, error) {
	logs, _, err := uc.auditRepo.List(ctx, 0, 10000, filters)
	if err != nil {
		return nil, err
	}

	switch format {
	case "csv":
		return uc.exportCSV(logs)
	case "json":
		return uc.exportJSON(logs)
	default:
		return nil, fmt.Errorf("unsupported export format: %s", format)
	}
}

func (uc *AuditUseCase) exportCSV(logs []domain.AuditLog) ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteString("Timestamp,EventType,Severity,Hostname,Username,URL,Action,Result,Details,IPAddress\n")
	for _, log := range logs {
		buf.WriteString(fmt.Sprintf("%s,%s,%s,%s,%s,%s,%s,%s,%s,%s\n",
			log.Timestamp.Format(time.RFC3339),
			log.EventType,
			log.Severity,
			log.Hostname,
			log.Username,
			log.URL,
			log.Action,
			log.Result,
			log.Details,
			log.IPAddress,
		))
	}
	return buf.Bytes(), nil
}

func (uc *AuditUseCase) exportJSON(logs []domain.AuditLog) ([]byte, error) {
	return json.MarshalIndent(logs, "", "  ")
}
