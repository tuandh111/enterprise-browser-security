package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Role represents user roles in the system
type Role string

const (
	RoleSuperAdmin Role = "super_admin"
	RoleAdmin      Role = "admin"
	RoleOperator   Role = "operator"
	RoleViewer     Role = "viewer"
	RoleExtension  Role = "extension"
)

// User represents a system user
type User struct {
	ID           uuid.UUID      `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	Email        string         `json:"email" gorm:"uniqueIndex;not null" validate:"required,email"`
	Username     string         `json:"username" gorm:"uniqueIndex;not null"`
	DisplayName  string         `json:"display_name"`
	PasswordHash string         `json:"-" gorm:"not null"`
	Roles        []string       `json:"roles" gorm:"type:text[];default:'{}'"`
	DepartmentID *uuid.UUID     `json:"department_id" gorm:"type:uuid"`
	Department   *Department    `json:"department,omitempty" gorm:"foreignKey:DepartmentID"`
	IsActive     bool           `json:"is_active" gorm:"default:true"`
	IsADUser     bool           `json:"is_ad_user" gorm:"default:false"`
	ADSID        string         `json:"ad_sid,omitempty" gorm:"column:ad_sid"`
	ADGroups     []string       `json:"ad_groups" gorm:"type:text[];default:'{}'"` // ← THÊM DÒNG NÀY
	LastLoginAt  *time.Time     `json:"last_login_at"`
	LastLoginIP  string         `json:"last_login_ip"`
	FailedLogins int            `json:"failed_logins" gorm:"default:0"`
	LockedUntil  *time.Time     `json:"locked_until"`
	CreatedAt    time.Time      `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt    time.Time      `json:"updated_at" gorm:"autoUpdateTime"`
	DeletedAt    gorm.DeletedAt `json:"-" gorm:"index"`
}

func (User) TableName() string {
	return "users"
}

// Department represents an organizational department
type Department struct {
	ID          uuid.UUID    `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	Name        string       `json:"name" gorm:"not null"`
	Description string       `json:"description"`
	ParentID    *uuid.UUID   `json:"parent_id" gorm:"type:uuid"`
	Parent      *Department  `json:"parent,omitempty" gorm:"foreignKey:ParentID"`
	Children    []Department `json:"children,omitempty" gorm:"foreignKey:ParentID"`
	Users       []User       `json:"users,omitempty" gorm:"foreignKey:DepartmentID"`
	Policies    []Policy     `json:"policies,omitempty" gorm:"many2many:department_policies;"`
	IsActive    bool         `json:"is_active" gorm:"default:true"`
	CreatedAt   time.Time    `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt   time.Time    `json:"updated_at" gorm:"autoUpdateTime"`
}

func (Department) TableName() string {
	return "departments"
}

// Device represents a managed endpoint device
type Device struct {
	ID                uuid.UUID      `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	DeviceUUID        string         `json:"device_uuid" gorm:"uniqueIndex;not null"`
	Hostname          string         `json:"hostname" gorm:"not null"`
	Username          string         `json:"username"`
	ADUsername        string         `json:"ad_username"`
	ADGroups          []string       `json:"ad_groups" gorm:"type:text[];default:'{}'"`
	OSVersion         string         `json:"os_version"`
	BrowserVersion    string         `json:"browser_version"`
	ExtensionVersion  string         `json:"extension_version"`
	DepartmentID      *uuid.UUID     `json:"department_id" gorm:"type:uuid"`
	Department        *Department    `json:"department,omitempty" gorm:"foreignKey:DepartmentID"`
	UserID            *uuid.UUID     `json:"user_id" gorm:"type:uuid"`
	User              *User          `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Status            DeviceStatus   `json:"status" gorm:"default:'pending'"`
	IPAddress         string         `json:"ip_address"`
	MACAddress        string         `json:"mac_address"`
	LastSeenAt        *time.Time     `json:"last_seen_at"`
	LastSyncAt        *time.Time     `json:"last_sync_at"`
	RegisteredAt      time.Time      `json:"registered_at" gorm:"autoCreateTime"`
	IsCompliant       bool           `json:"is_compliant" gorm:"default:false"`
	ComplianceDetails string         `json:"compliance_details"`
	OfflinePolicy     []byte         `json:"-" gorm:"type:jsonb"`
	CreatedAt         time.Time      `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt         time.Time      `json:"updated_at" gorm:"autoUpdateTime"`
	DeletedAt         gorm.DeletedAt `json:"-" gorm:"index"`
	Policies          []Policy       `json:"policies,omitempty" gorm:"many2many:device_policies;"`
}

func (Device) TableName() string {
	return "devices"
}

type DeviceStatus string

const (
	DeviceStatusPending    DeviceStatus = "pending"
	DeviceStatusActive     DeviceStatus = "active"
	DeviceStatusInactive   DeviceStatus = "inactive"
	DeviceStatusBlocked    DeviceStatus = "blocked"
	DeviceStatusQuarantine DeviceStatus = "quarantine"
)

// Policy represents a security policy
type Policy struct {
	ID            uuid.UUID      `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	Name          string         `json:"name" gorm:"not null"`
	Description   string         `json:"description"`
	Priority      int            `json:"priority" gorm:"default:0"`
	IsActive      bool           `json:"is_active" gorm:"default:true"`
	IsGlobal      bool           `json:"is_global" gorm:"default:false"`
	DepartmentID  *uuid.UUID     `json:"department_id" gorm:"type:uuid"`
	Department    *Department    `json:"department,omitempty" gorm:"foreignKey:DepartmentID"`
	URLRules      []URLRule      `json:"url_rules,omitempty" gorm:"foreignKey:PolicyID"`
	FileRules     []FileRule     `json:"file_rules,omitempty" gorm:"foreignKey:PolicyID"`
	Devices       []Device       `json:"devices,omitempty" gorm:"many2many:device_policies;"`
	Departments   []Department   `json:"departments,omitempty" gorm:"many2many:department_policies;"`
	ADGroups      []string       `json:"ad_groups" gorm:"type:text[];default:'{}'"`
	ScheduleStart *time.Time     `json:"schedule_start"`
	ScheduleEnd   *time.Time     `json:"schedule_end"`
	CreatedBy     uuid.UUID      `json:"created_by" gorm:"type:uuid"`
	CreatedAt     time.Time      `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt     time.Time      `json:"updated_at" gorm:"autoUpdateTime"`
	DeletedAt     gorm.DeletedAt `json:"-" gorm:"index"`
}

func (Policy) TableName() string {
	return "policies"
}

// URLRule represents URL filtering rules
type URLRule struct {
	ID           uuid.UUID   `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	PolicyID     uuid.UUID   `json:"policy_id" gorm:"type:uuid;not null"`
	Policy       *Policy     `json:"policy,omitempty" gorm:"foreignKey:PolicyID"`
	RuleType     URLRuleType `json:"rule_type" gorm:"not null"`
	Pattern      string      `json:"pattern" gorm:"not null"`
	Action       RuleAction  `json:"action" gorm:"not null"`
	Category     string      `json:"category"`
	Description  string      `json:"description"`
	IsRegex      bool        `json:"is_regex" gorm:"default:false"`
	IsWildcard   bool        `json:"is_wildcard" gorm:"default:false"`
	Priority     int         `json:"priority" gorm:"default:0"`
	IsActive     bool        `json:"is_active" gorm:"default:true"`
	LogLevel     LogLevel    `json:"log_level" gorm:"default:'info'"`
	BlockMessage string      `json:"block_message"`
	CreatedAt    time.Time   `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt    time.Time   `json:"updated_at" gorm:"autoUpdateTime"`
}

func (URLRule) TableName() string {
	return "url_rules"
}

type URLRuleType string

const (
	URLRuleTypeBlacklist URLRuleType = "blacklist"
	URLRuleTypeWhitelist URLRuleType = "whitelist"
	URLRuleTypeCategory  URLRuleType = "category"
)

type RuleAction string

const (
	RuleActionBlock RuleAction = "block"
	RuleActionAllow RuleAction = "allow"
	RuleActionLog   RuleAction = "log"
	RuleActionWarn  RuleAction = "warn"
)

type LogLevel string

const (
	LogLevelDebug LogLevel = "debug"
	LogLevelInfo  LogLevel = "info"
	LogLevelWarn  LogLevel = "warn"
	LogLevelError LogLevel = "error"
)

// FileRule represents file upload/download control rules
type FileRule struct {
	ID             uuid.UUID    `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	PolicyID       uuid.UUID    `json:"policy_id" gorm:"type:uuid;not null"`
	Policy         *Policy      `json:"policy,omitempty" gorm:"foreignKey:PolicyID"`
	RuleType       FileRuleType `json:"rule_type" gorm:"not null"`
	Action         RuleAction   `json:"action" gorm:"not null"`
	FileExtensions []string     `json:"file_extensions" gorm:"type:text[];default:'{}'"`
	MimeTypes      []string     `json:"mime_types" gorm:"type:text[];default:'{}'"`
	MaxFileSize    int64        `json:"max_file_size" gorm:"default:0"`
	URLPattern     string       `json:"url_pattern"`
	IsRegex        bool         `json:"is_regex" gorm:"default:false"`
	Description    string       `json:"description"`
	IsActive       bool         `json:"is_active" gorm:"default:true"`
	BlockMessage   string       `json:"block_message"`
	CreatedAt      time.Time    `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt      time.Time    `json:"updated_at" gorm:"autoUpdateTime"`
}

func (FileRule) TableName() string {
	return "file_rules"
}

type FileRuleType string

const (
	FileRuleTypeUpload    FileRuleType = "upload"
	FileRuleTypeDownload  FileRuleType = "download"
	FileRuleTypeExtension FileRuleType = "extension"
)

// AuditLog represents security audit events
type AuditLog struct {
	ID          uuid.UUID      `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	EventType   AuditEventType `json:"event_type" gorm:"not null"`
	Severity    SeverityLevel  `json:"severity" gorm:"not null"`
	DeviceID    *uuid.UUID     `json:"device_id" gorm:"type:uuid"`
	Device      *Device        `json:"device,omitempty" gorm:"foreignKey:DeviceID"`
	UserID      *uuid.UUID     `json:"user_id" gorm:"type:uuid"`
	User        *User          `json:"user,omitempty" gorm:"foreignKey:UserID"`
	PolicyID    *uuid.UUID     `json:"policy_id" gorm:"type:uuid"`
	Policy      *Policy        `json:"policy,omitempty" gorm:"foreignKey:PolicyID"`
	URL         string         `json:"url"`
	Action      string         `json:"action"`
	Result      string         `json:"result"`
	Details     string         `json:"details"`
	IPAddress   string         `json:"ip_address"`
	UserAgent   string         `json:"user_agent"`
	Hostname    string         `json:"hostname"`
	Username    string         `json:"username"`
	ADGroups    []string       `json:"ad_groups" gorm:"type:text[];default:'{}'"`
	FileName    string         `json:"file_name"`
	FileSize    int64          `json:"file_size"`
	FileType    string         `json:"file_type"`
	RequestID   string         `json:"request_id"`
	Timestamp   time.Time      `json:"timestamp" gorm:"autoCreateTime"`
	ProcessedAt *time.Time     `json:"processed_at"`
}

func (AuditLog) TableName() string {
	return "audit_logs"
}

type AuditEventType string

const (
	AuditEventURLBlocked          AuditEventType = "url_blocked"
	AuditEventURLAllowed          AuditEventType = "url_allowed"
	AuditEventFileUploadBlocked   AuditEventType = "file_upload_blocked"
	AuditEventFileDownloadBlocked AuditEventType = "file_download_blocked"
	AuditEventPolicyApplied       AuditEventType = "policy_applied"
	AuditEventPolicyChanged       AuditEventType = "policy_changed"
	AuditEventDeviceRegistered    AuditEventType = "device_registered"
	AuditEventDeviceSynced        AuditEventType = "device_synced"
	AuditEventLoginSuccess        AuditEventType = "login_success"
	AuditEventLoginFailed         AuditEventType = "login_failed"
	AuditEventLogout              AuditEventType = "logout"
	AuditEventTamperDetected      AuditEventType = "tamper_detected"
	AuditEventConfigChanged       AuditEventType = "config_changed"
	AuditEventAlertTriggered      AuditEventType = "alert_triggered"
)

type SeverityLevel string

const (
	SeverityLow      SeverityLevel = "low"
	SeverityMedium   SeverityLevel = "medium"
	SeverityHigh     SeverityLevel = "high"
	SeverityCritical SeverityLevel = "critical"
)

// RefreshToken represents JWT refresh tokens
type RefreshToken struct {
	ID        uuid.UUID `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	UserID    uuid.UUID `json:"user_id" gorm:"type:uuid;not null"`
	Token     string    `json:"token" gorm:"uniqueIndex;not null"`
	ExpiresAt time.Time `json:"expires_at" gorm:"not null"`
	Revoked   bool      `json:"revoked" gorm:"default:false"`
	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	IPAddress string    `json:"ip_address"`
	UserAgent string    `json:"user_agent"`
}

func (RefreshToken) TableName() string {
	return "refresh_tokens"
}

// Settings represents system settings
type Settings struct {
	ID                   uuid.UUID  `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	DefaultPolicyID      *uuid.UUID `json:"default_policy_id" gorm:"type:uuid"`
	AlertEmailRecipients []string   `json:"alert_email_recipients" gorm:"type:text[];default:'{}'"`
	AlertOnHighSeverity  bool       `json:"alert_on_high_severity" gorm:"default:true"`
	AlertOnTamper        bool       `json:"alert_on_tamper" gorm:"default:true"`
	AuditRetentionDays   int        `json:"audit_retention_days" gorm:"default:90"`
	MaxLoginAttempts     int        `json:"max_login_attempts" gorm:"default:5"`
	LockoutDuration      int        `json:"lockout_duration_minutes" gorm:"default:30"`
	RequireMFA           bool       `json:"require_mfa" gorm:"default:false"`
	SessionTimeout       int        `json:"session_timeout_minutes" gorm:"default:60"`
	UpdatedAt            time.Time  `json:"updated_at" gorm:"autoUpdateTime"`
	UpdatedBy            uuid.UUID  `json:"updated_by" gorm:"type:uuid"`
}

func (Settings) TableName() string {
	return "settings"
}
