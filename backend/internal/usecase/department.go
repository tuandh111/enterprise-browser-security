package usecase

import (
	"context"
	"fmt"

	"github.com/enterprise-browser-security/backend/internal/domain"
	"github.com/google/uuid"
)

type DepartmentUseCase struct {
	deptRepo DepartmentRepository
}

func NewDepartmentUseCase(deptRepo DepartmentRepository) *DepartmentUseCase {
	return &DepartmentUseCase{deptRepo: deptRepo}
}

type CreateDepartmentRequest struct {
	Name        string     `json:"name" validate:"required"`
	Description string     `json:"description"`
	ParentID    *uuid.UUID `json:"parent_id"`
}

func (uc *DepartmentUseCase) Create(ctx context.Context, req CreateDepartmentRequest) (*domain.Department, error) {
	dept := &domain.Department{
		Name:        req.Name,
		Description: req.Description,
		ParentID:    req.ParentID,
		IsActive:    true,
	}

	if err := uc.deptRepo.Create(ctx, dept); err != nil {
		return nil, fmt.Errorf("failed to create department: %w", err)
	}

	return dept, nil
}

func (uc *DepartmentUseCase) GetByID(ctx context.Context, id uuid.UUID) (*domain.Department, error) {
	return uc.deptRepo.GetByID(ctx, id)
}

func (uc *DepartmentUseCase) List(ctx context.Context, offset, limit int, filters map[string]interface{}) ([]domain.Department, int64, error) {
	return uc.deptRepo.List(ctx, offset, limit, filters)
}

func (uc *DepartmentUseCase) Update(ctx context.Context, id uuid.UUID, req CreateDepartmentRequest) (*domain.Department, error) {
	dept, err := uc.deptRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("department not found: %w", err)
	}

	if req.Name != "" {
		dept.Name = req.Name
	}
	if req.Description != "" {
		dept.Description = req.Description
	}
	if req.ParentID != nil {
		dept.ParentID = req.ParentID
	}

	if err := uc.deptRepo.Update(ctx, dept); err != nil {
		return nil, fmt.Errorf("failed to update department: %w", err)
	}

	return dept, nil
}

func (uc *DepartmentUseCase) Delete(ctx context.Context, id uuid.UUID) error {
	return uc.deptRepo.Delete(ctx, id)
}

func (uc *DepartmentUseCase) GetUsers(ctx context.Context, id uuid.UUID) ([]domain.User, error) {
	return uc.deptRepo.GetUsers(ctx, id)
}

func (uc *DepartmentUseCase) GetDevices(ctx context.Context, id uuid.UUID) ([]domain.Device, error) {
	return uc.deptRepo.GetDevices(ctx, id)
}
