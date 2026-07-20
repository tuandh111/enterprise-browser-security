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

type UserRepository struct {
	*BaseRepository
}

func NewUserRepository(db *gorm.DB, redis *redis.Client) *UserRepository {
	return &UserRepository{BaseRepository: NewBaseRepository(db, redis)}
}

func (r *UserRepository) Create(ctx context.Context, user *domain.User) error {
	return r.DB.WithContext(ctx).Create(user).Error
}

func (r *UserRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	cacheKey := fmt.Sprintf("user:%s", id.String())

	cached, err := r.CacheGet(ctx, cacheKey)
	if err == nil && cached != "" {
		var user domain.User
		if err := json.Unmarshal([]byte(cached), &user); err == nil {
			return &user, nil
		}
	}

	var user domain.User
	if err := r.DB.WithContext(ctx).Preload("Department").First(&user, "id = ?", id).Error; err != nil {
		return nil, err
	}

	if data, err := json.Marshal(user); err == nil {
		r.CacheSet(ctx, cacheKey, data, 5*time.Minute)
	}

	return &user, nil
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	var user domain.User
	if err := r.DB.WithContext(ctx).Preload("Department").First(&user, "email = ?", email).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) GetByUsername(ctx context.Context, username string) (*domain.User, error) {
	var user domain.User
	if err := r.DB.WithContext(ctx).Preload("Department").First(&user, "username = ?", username).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) List(ctx context.Context, offset, limit int, filters map[string]interface{}) ([]domain.User, int64, error) {
	var users []domain.User
	var count int64

	query := r.DB.WithContext(ctx).Model(&domain.User{}).Preload("Department")

	for key, value := range filters {
		query = query.Where(fmt.Sprintf("%s = ?", key), value)
	}

	if err := query.Count(&count).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Offset(offset).Limit(limit).Order("created_at DESC").Find(&users).Error; err != nil {
		return nil, 0, err
	}

	return users, count, nil
}

func (r *UserRepository) Update(ctx context.Context, user *domain.User) error {
	if err := r.DB.WithContext(ctx).Save(user).Error; err != nil {
		return err
	}
	r.CacheDelete(ctx, fmt.Sprintf("user:%s", user.ID.String()))
	return nil
}

func (r *UserRepository) Delete(ctx context.Context, id uuid.UUID) error {
	if err := r.DB.WithContext(ctx).Delete(&domain.User{}, "id = ?", id).Error; err != nil {
		return err
	}
	r.CacheDelete(ctx, fmt.Sprintf("user:%s", id.String()))
	return nil
}

func (r *UserRepository) UpdateLastLogin(ctx context.Context, id uuid.UUID, ip string) error {
	now := time.Now().UTC()
	return r.DB.WithContext(ctx).Model(&domain.User{}).Where("id = ?", id).Updates(map[string]interface{}{
		"last_login_at": now,
		"last_login_ip": ip,
		"failed_logins": 0,
		"locked_until":  nil,
	}).Error
}

func (r *UserRepository) IncrementFailedLogins(ctx context.Context, id uuid.UUID) error {
	return r.DB.WithContext(ctx).Model(&domain.User{}).Where("id = ?", id).UpdateColumn("failed_logins", gorm.Expr("failed_logins + 1")).Error
}

func (r *UserRepository) LockAccount(ctx context.Context, id uuid.UUID, until time.Time) error {
	return r.DB.WithContext(ctx).Model(&domain.User{}).Where("id = ?", id).Updates(map[string]interface{}{
		"locked_until": until,
	}).Error
}
func (r *UserRepository) GetFirstUser(ctx context.Context) (*domain.User, error) {
    var user domain.User
    // Dùng Raw SQL để debug
    result := r.DB.WithContext(ctx).Raw("SELECT * FROM users LIMIT 1").Scan(&user)
    if result.Error != nil {
        return nil, result.Error
    }
    if result.RowsAffected == 0 {
        return nil, fmt.Errorf("no rows found")
    }
    return &user, nil
}