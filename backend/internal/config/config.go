package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Environment string
	Server      ServerConfig
	Database    DatabaseConfig
	Redis       RedisConfig
	JWT         JWTConfig
	Security    SecurityConfig
	CORS        CORSConfig
	AD          ADConfig
	Extension   ExtensionConfig
	LogLevel    string
	LogFormat   string
	LogOutput   string
}

type ServerConfig struct {
	Host         string
	Port         string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	IdleTimeout  time.Duration
}

type DatabaseConfig struct {
	Host            string
	Port            string
	User            string
	Password        string
	Name            string
	SSLMode         string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

type RedisConfig struct {
	Host         string
	Port         string
	Password     string
	DB           int
	PoolSize     int
	MinIdleConns int
}

type JWTConfig struct {
	Secret           string
	RefreshSecret    string
	AccessTokenExpiry  time.Duration
	RefreshTokenExpiry time.Duration
}

type SecurityConfig struct {
	BcryptCost        int
	RateLimitRequests int
	RateLimitWindow   time.Duration
}

type CORSConfig struct {
	AllowedOrigins []string
	AllowedMethods []string
	AllowedHeaders []string
}

type ADConfig struct {
	Enabled         bool
	Server          string
	Port            int
	BaseDN          string
	BindDN          string
	BindPassword    string
	UserFilter      string
	GroupFilter     string
	TLSEnabled      bool
	TLSSkipVerify   bool
}

type ExtensionConfig struct {
	ID              string
	Version         string
	SyncInterval    time.Duration
	CacheTTL        time.Duration
	OfflinePolicyTTL time.Duration
}

func Load() *Config {
	_ = godotenv.Load()

	return &Config{
		Environment: getEnv("ENVIRONMENT", "development"),
		Server: ServerConfig{
			Host:         getEnv("SERVER_HOST", "0.0.0.0"),
			Port:         getEnv("SERVER_PORT", "8080"),
			ReadTimeout:  parseDuration(getEnv("SERVER_READ_TIMEOUT", "30s")),
			WriteTimeout: parseDuration(getEnv("SERVER_WRITE_TIMEOUT", "30s")),
			IdleTimeout:  parseDuration(getEnv("SERVER_IDLE_TIMEOUT", "120s")),
		},
		Database: DatabaseConfig{
			Host:            getEnv("DB_HOST", "localhost"),
			Port:            getEnv("DB_PORT", "5432"),
			User:            getEnv("DB_USER", "enterprise_sec"),
			Password:        getEnv("DB_PASSWORD", "password"),
			Name:            getEnv("DB_NAME", "enterprise_browser_security"),
			SSLMode:         getEnv("DB_SSL_MODE", "disable"),
			MaxOpenConns:    parseInt(getEnv("DB_MAX_OPEN_CONNS", "25")),
			MaxIdleConns:    parseInt(getEnv("DB_MAX_IDLE_CONNS", "10")),
			ConnMaxLifetime: parseDuration(getEnv("DB_CONN_MAX_LIFETIME", "1h")),
		},
		Redis: RedisConfig{
			Host:         getEnv("REDIS_HOST", "localhost"),
			Port:         getEnv("REDIS_PORT", "6379"),
			Password:     getEnv("REDIS_PASSWORD", ""),
			DB:           parseInt(getEnv("REDIS_DB", "0")),
			PoolSize:     parseInt(getEnv("REDIS_POOL_SIZE", "10")),
			MinIdleConns: parseInt(getEnv("REDIS_MIN_IDLE_CONNS", "5")),
		},
		JWT: JWTConfig{
			Secret:             getEnv("JWT_SECRET", "default-secret-change-in-production"),
			RefreshSecret:      getEnv("JWT_REFRESH_SECRET", "default-refresh-secret-change-in-production"),
			AccessTokenExpiry:  parseDuration(getEnv("JWT_ACCESS_TOKEN_EXPIRY", "15m")),
			RefreshTokenExpiry: parseDuration(getEnv("JWT_REFRESH_TOKEN_EXPIRY", "7d")),
		},
		Security: SecurityConfig{
			BcryptCost:        parseInt(getEnv("BCRYPT_COST", "12")),
			RateLimitRequests: parseInt(getEnv("RATE_LIMIT_REQUESTS", "100")),
			RateLimitWindow:   parseDuration(getEnv("RATE_LIMIT_WINDOW", "1m")),
		},
		CORS: CORSConfig{
			AllowedOrigins: strings.Split(getEnv("CORS_ALLOWED_ORIGINS", "*"), ","),
			AllowedMethods: strings.Split(getEnv("CORS_ALLOWED_METHODS", "GET,POST,PUT,DELETE,OPTIONS,PATCH"), ","),
			AllowedHeaders: strings.Split(getEnv("CORS_ALLOWED_HEADERS", "Content-Type,Authorization"), ","),
		},
		AD: ADConfig{
			Enabled:       parseBool(getEnv("AD_ENABLED", "false")),
			Server:        getEnv("AD_SERVER", ""),
			Port:          parseInt(getEnv("AD_PORT", "636")),
			BaseDN:        getEnv("AD_BASE_DN", ""),
			BindDN:        getEnv("AD_BIND_DN", ""),
			BindPassword:  getEnv("AD_BIND_PASSWORD", ""),
			UserFilter:    getEnv("AD_USER_FILTER", "(sAMAccountName=%s)"),
			GroupFilter:   getEnv("AD_GROUP_FILTER", "(&(objectClass=group)(member=%s))"),
			TLSEnabled:    parseBool(getEnv("AD_TLS_ENABLED", "true")),
			TLSSkipVerify: parseBool(getEnv("AD_TLS_SKIP_VERIFY", "false")),
		},
		Extension: ExtensionConfig{
			ID:               getEnv("EXTENSION_ID", "enterprise-browser-security"),
			Version:          getEnv("EXTENSION_VERSION", "1.0.0"),
			SyncInterval:     parseDuration(getEnv("POLICY_SYNC_INTERVAL", "30s")),
			CacheTTL:         parseDuration(getEnv("POLICY_CACHE_TTL", "5m")),
			OfflinePolicyTTL: parseDuration(getEnv("OFFLINE_POLICY_TTL", "24h")),
		},
		LogLevel: getEnv("LOG_LEVEL", "info"),
		LogFormat: getEnv("LOG_FORMAT", "json"),
		LogOutput: getEnv("LOG_OUTPUT", "stdout"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func parseInt(value string) int {
	i, err := strconv.Atoi(value)
	if err != nil {
		return 0
	}
	return i
}

func parseBool(value string) bool {
	b, err := strconv.ParseBool(value)
	if err != nil {
		return false
	}
	return b
}

func parseDuration(value string) time.Duration {
	d, err := time.ParseDuration(value)
	if err != nil {
		return time.Minute
	}
	return d
}

func (c *Config) DatabaseDSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		c.Database.Host,
		c.Database.Port,
		c.Database.User,
		c.Database.Password,
		c.Database.Name,
		c.Database.SSLMode,
	)
}

func (c *Config) RedisAddr() string {
	return fmt.Sprintf("%s:%s", c.Redis.Host, c.Redis.Port)
}
