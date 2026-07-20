package usecase

import (
	"context"
	"fmt"

	"github.com/enterprise-browser-security/backend/internal/domain"
	"github.com/enterprise-browser-security/backend/pkg/adclient"
	"github.com/google/uuid"
)

type UserUseCase struct {
	userRepo   UserRepository
	deptRepo   DepartmentRepository
	deviceRepo DeviceRepository // ← Chỉ thêm dòng này
	adClient   *adclient.Client
}

func NewUserUseCase(userRepo UserRepository, deptRepo DepartmentRepository, adClient *adclient.Client) *UserUseCase {
	return &UserUseCase{
		userRepo: userRepo,
		deptRepo: deptRepo,
		adClient: adClient,
	}
}

type CreateUserRequest struct {
	Email        string     `json:"email" validate:"required,email"`
	Username     string     `json:"username" validate:"required"`
	DisplayName  string     `json:"display_name"`
	Password     string     `json:"password" validate:"required,min=8"`
	Roles        []string   `json:"roles"`
	DepartmentID *uuid.UUID `json:"department_id"`
}

type UpdateUserRequest struct {
	Email        string     `json:"email"`
	DisplayName  string     `json:"display_name"`
	Roles        []string   `json:"roles"`
	DepartmentID *uuid.UUID `json:"department_id"`
	IsActive     *bool      `json:"is_active"`
}

func (uc *UserUseCase) Create(ctx context.Context, req CreateUserRequest) (*domain.User, error) {
	// Check if user already exists
	_, err := uc.userRepo.GetByEmail(ctx, req.Email)
	if err == nil {
		return nil, fmt.Errorf("user with email %s already exists", req.Email)
	}

	_, err = uc.userRepo.GetByUsername(ctx, req.Username)
	if err == nil {
		return nil, fmt.Errorf("user with username %s already exists", req.Username)
	}

	user := &domain.User{
		Email:        req.Email,
		Username:     req.Username,
		DisplayName:  req.DisplayName,
		Roles:        req.Roles,
		DepartmentID: req.DepartmentID,
		IsActive:     true,
	}

	if err := uc.userRepo.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return user, nil
}

func (uc *UserUseCase) GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	return uc.userRepo.GetByID(ctx, id)
}

func (uc *UserUseCase) List(ctx context.Context, offset, limit int, filters map[string]interface{}) ([]domain.User, int64, error) {
	return uc.userRepo.List(ctx, offset, limit, filters)
}

func (uc *UserUseCase) Update(ctx context.Context, id uuid.UUID, req UpdateUserRequest) (*domain.User, error) {
	user, err := uc.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	if req.Email != "" {
		user.Email = req.Email
	}
	if req.DisplayName != "" {
		user.DisplayName = req.DisplayName
	}
	if req.Roles != nil {
		user.Roles = req.Roles
	}
	if req.DepartmentID != nil {
		user.DepartmentID = req.DepartmentID
	}
	if req.IsActive != nil {
		user.IsActive = *req.IsActive
	}

	if err := uc.userRepo.Update(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	return user, nil
}

func (uc *UserUseCase) Delete(ctx context.Context, id uuid.UUID) error {
	return uc.userRepo.Delete(ctx, id)
}

func (uc *UserUseCase) UpdateRoles(ctx context.Context, id uuid.UUID, roles []string) (*domain.User, error) {
	user, err := uc.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	user.Roles = roles
	if err := uc.userRepo.Update(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

func (uc *UserUseCase) GetDevices(ctx context.Context, userID uuid.UUID) ([]domain.Device, error) {
	return uc.deviceRepo.GetByUser(ctx, userID)
}

func (uc *UserUseCase) SyncADUsers(ctx context.Context) (int, error) {
	if uc.adClient == nil {
		return 0, fmt.Errorf("AD client not configured")
	}

	adUsers, err := uc.adClient.GetAllUsers()
	if err != nil {
		return 0, err
	}

	created := 0
	for _, adUser := range adUsers {
		_, err := uc.userRepo.GetByUsername(ctx, adUser.Username)
		if err != nil {
			// User doesn't exist, create it
			user := &domain.User{
				Email:       adUser.Email,
				Username:    adUser.Username,
				DisplayName: adUser.DisplayName,
				Roles:       []string{string(domain.RoleViewer)},
				IsADUser:    true,
				ADSID:       adUser.SID,
				IsActive:    true,
			}
			if err := uc.userRepo.Create(ctx, user); err != nil {
				continue
			}
			created++
		}
	}

	return created, nil
}


