package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/enterprise-browser-security/backend/internal/config"
	"github.com/enterprise-browser-security/backend/internal/domain"
	"github.com/go-redis/redis/v8"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func NewPostgresDB(cfg config.DatabaseConfig) (*gorm.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.Name, cfg.SSLMode,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
		NowFunc: func() time.Time {
			return time.Now().UTC()
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}

	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(cfg.ConnMaxLifetime)

	return db, nil
}

func RunMigrations(db *gorm.DB) error {
	return db.AutoMigrate(
		&domain.User{},
		&domain.Department{},
		&domain.Device{},
		&domain.Policy{},
		&domain.URLRule{},
		&domain.FileRule{},
		&domain.AuditLog{},
		&domain.RefreshToken{},
		&domain.Settings{},
	)
}

func NewRedisClient(cfg config.RedisConfig) *redis.Client {
	client := redis.NewClient(&redis.Options{
		Addr:         fmt.Sprintf("%s:%s", cfg.Host, cfg.Port),
		Password:     cfg.Password,
		DB:           cfg.DB,
		PoolSize:     cfg.PoolSize,
		MinIdleConns: cfg.MinIdleConns,
	})
	return client
}

type BaseRepository struct {
	DB    *gorm.DB
	Redis *redis.Client
}

func NewBaseRepository(db *gorm.DB, redis *redis.Client) *BaseRepository {
	return &BaseRepository{DB: db, Redis: redis}
}

func (r *BaseRepository) WithTx(ctx context.Context, fn func(*gorm.DB) error) error {
	return r.DB.WithContext(ctx).Transaction(fn)
}

func (r *BaseRepository) CacheSet(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	return r.Redis.Set(ctx, key, value, ttl).Err()
}

func (r *BaseRepository) CacheGet(ctx context.Context, key string) (string, error) {
	return r.Redis.Get(ctx, key).Result()
}

func (r *BaseRepository) CacheDelete(ctx context.Context, key string) error {
	return r.Redis.Del(ctx, key).Err()
}

func (r *BaseRepository) CacheDeletePattern(ctx context.Context, pattern string) error {
	keys, err := r.Redis.Keys(ctx, pattern).Result()
	if err != nil {
		return err
	}
	if len(keys) > 0 {
		return r.Redis.Del(ctx, keys...).Err()
	}
	return nil
}
