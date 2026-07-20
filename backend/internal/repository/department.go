package repository

import (
	"context"
	"fmt"

	"github.com/enterprise-browser-security/backend/internal/domain"
	"github.com/go-redis/redis/v8"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type DepartmentRepository struct {
	*BaseRepository
}

func NewDepartmentRepository(db *gorm.DB, redis *redis.Client) *DepartmentRepository {
	return &DepartmentRepository{BaseRepository: NewBaseRepository(db, redis)}
}

func (r *DepartmentRepository) Create(ctx context.Context, dept *domain.Department) error {
	return r.DB.WithContext(ctx).Create(dept).Error
}

func (r *DepartmentRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Department, error) {
	var dept domain.Department
	if err := r.DB.WithContext(ctx).Preload("Parent").Preload("Children").First(&dept, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &dept, nil
}

func (r *DepartmentRepository) List(ctx context.Context, offset, limit int, filters map[string]interface{}) ([]domain.Department, int64, error) {
	var departments []domain.Department
	var count int64

	query := r.DB.WithContext(ctx).Model(&domain.Department{}).Preload("Parent")

	for key, value := range filters {
		query = query.Where(fmt.Sprintf("%s = ?", key), value)
	}

	if err := query.Count(&count).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Offset(offset).Limit(limit).Order("name ASC").Find(&departments).Error; err != nil {
		return nil, 0, err
	}

	return departments, count, nil
}

func (r *DepartmentRepository) Update(ctx context.Context, dept *domain.Department) error {
	return r.DB.WithContext(ctx).Save(dept).Error
}

func (r *DepartmentRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.DB.WithContext(ctx).Delete(&domain.Department{}, "id = ?", id).Error
}

func (r *DepartmentRepository) GetUsers(ctx context.Context, deptID uuid.UUID) ([]domain.User, error) {
	var users []domain.User
	if err := r.DB.WithContext(ctx).Where("department_id = ?", deptID).Find(&users).Error; err != nil {
		return nil, err
	}
	return users, nil
}

func (r *DepartmentRepository) GetDevices(ctx context.Context, deptID uuid.UUID) ([]domain.Device, error) {
	var devices []domain.Device
	if err := r.DB.WithContext(ctx).Where("department_id = ?", deptID).Find(&devices).Error; err != nil {
		return nil, err
	}
	return devices, nil
}
