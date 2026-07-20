-- Create extensions
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Users table
CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    email VARCHAR(255) UNIQUE NOT NULL,
    username VARCHAR(100) UNIQUE NOT NULL,
    display_name VARCHAR(255),
    password_hash VARCHAR(255) NOT NULL,
    roles TEXT[] DEFAULT '{}',
    department_id UUID,
    is_active BOOLEAN DEFAULT true,
    is_ad_user BOOLEAN DEFAULT false,
    ad_sid VARCHAR(255),
    last_login_at TIMESTAMP WITH TIME ZONE,
    last_login_ip VARCHAR(45),
    failed_logins INTEGER DEFAULT 0,
    locked_until TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    deleted_at TIMESTAMP WITH TIME ZONE
);

-- Departments table
CREATE TABLE IF NOT EXISTS departments (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(255) NOT NULL,
    description TEXT,
    parent_id UUID,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Devices table
CREATE TABLE IF NOT EXISTS devices (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    device_uuid VARCHAR(255) UNIQUE NOT NULL,
    hostname VARCHAR(255) NOT NULL,
    username VARCHAR(100),
    ad_username VARCHAR(100),
    ad_groups TEXT[] DEFAULT '{}',
    os_version VARCHAR(100),
    browser_version VARCHAR(100),
    extension_version VARCHAR(50),
    department_id UUID,
    user_id UUID,
    status VARCHAR(50) DEFAULT 'pending',
    ip_address VARCHAR(45),
    mac_address VARCHAR(50),
    last_seen_at TIMESTAMP WITH TIME ZONE,
    last_sync_at TIMESTAMP WITH TIME ZONE,
    registered_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    is_compliant BOOLEAN DEFAULT false,
    compliance_details TEXT,
    offline_policy JSONB,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    deleted_at TIMESTAMP WITH TIME ZONE
);

-- Policies table
CREATE TABLE IF NOT EXISTS policies (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(255) NOT NULL,
    description TEXT,
    priority INTEGER DEFAULT 0,
    is_active BOOLEAN DEFAULT true,
    is_global BOOLEAN DEFAULT false,
    department_id UUID,
    ad_groups TEXT[] DEFAULT '{}',
    schedule_start TIMESTAMP WITH TIME ZONE,
    schedule_end TIMESTAMP WITH TIME ZONE,
    created_by UUID NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    deleted_at TIMESTAMP WITH TIME ZONE
);

-- URL Rules table
CREATE TABLE IF NOT EXISTS url_rules (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    policy_id UUID NOT NULL REFERENCES policies(id) ON DELETE CASCADE,
    rule_type VARCHAR(50) NOT NULL,
    pattern TEXT NOT NULL,
    action VARCHAR(50) NOT NULL,
    category VARCHAR(100),
    description TEXT,
    is_regex BOOLEAN DEFAULT false,
    is_wildcard BOOLEAN DEFAULT false,
    priority INTEGER DEFAULT 0,
    is_active BOOLEAN DEFAULT true,
    log_level VARCHAR(20) DEFAULT 'info',
    block_message TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- File Rules table
CREATE TABLE IF NOT EXISTS file_rules (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    policy_id UUID NOT NULL REFERENCES policies(id) ON DELETE CASCADE,
    rule_type VARCHAR(50) NOT NULL,
    action VARCHAR(50) NOT NULL,
    file_extensions TEXT[] DEFAULT '{}',
    mime_types TEXT[] DEFAULT '{}',
    max_file_size BIGINT DEFAULT 0,
    url_pattern TEXT,
    is_regex BOOLEAN DEFAULT false,
    description TEXT,
    is_active BOOLEAN DEFAULT true,
    block_message TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Audit Logs table
CREATE TABLE IF NOT EXISTS audit_logs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    event_type VARCHAR(100) NOT NULL,
    severity VARCHAR(20) NOT NULL,
    device_id UUID,
    user_id UUID,
    policy_id UUID,
    url TEXT,
    action VARCHAR(100),
    result VARCHAR(100),
    details TEXT,
    ip_address VARCHAR(45),
    user_agent TEXT,
    hostname VARCHAR(255),
    username VARCHAR(100),
    ad_groups TEXT[] DEFAULT '{}',
    file_name VARCHAR(500),
    file_size BIGINT,
    file_type VARCHAR(100),
    request_id VARCHAR(100),
    timestamp TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    processed_at TIMESTAMP WITH TIME ZONE
);

-- Refresh Tokens table
CREATE TABLE IF NOT EXISTS refresh_tokens (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL,
    token VARCHAR(500) UNIQUE NOT NULL,
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    revoked BOOLEAN DEFAULT false,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    ip_address VARCHAR(45),
    user_agent TEXT
);

-- Settings table
CREATE TABLE IF NOT EXISTS settings (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    default_policy_id UUID,
    alert_email_recipients TEXT[] DEFAULT '{}',
    alert_on_high_severity BOOLEAN DEFAULT true,
    alert_on_tamper BOOLEAN DEFAULT true,
    audit_retention_days INTEGER DEFAULT 90,
    max_login_attempts INTEGER DEFAULT 5,
    lockout_duration_minutes INTEGER DEFAULT 30,
    require_mfa BOOLEAN DEFAULT false,
    session_timeout_minutes INTEGER DEFAULT 60,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_by UUID
);

-- Junction tables
CREATE TABLE IF NOT EXISTS device_policies (
    device_id UUID NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
    policy_id UUID NOT NULL REFERENCES policies(id) ON DELETE CASCADE,
    PRIMARY KEY (device_id, policy_id)
);

CREATE TABLE IF NOT EXISTS department_policies (
    department_id UUID NOT NULL REFERENCES departments(id) ON DELETE CASCADE,
    policy_id UUID NOT NULL REFERENCES policies(id) ON DELETE CASCADE,
    PRIMARY KEY (department_id, policy_id)
);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
CREATE INDEX IF NOT EXISTS idx_users_username ON users(username);
CREATE INDEX IF NOT EXISTS idx_devices_uuid ON devices(device_uuid);
CREATE INDEX IF NOT EXISTS idx_devices_status ON devices(status);
CREATE INDEX IF NOT EXISTS idx_audit_timestamp ON audit_logs(timestamp);
CREATE INDEX IF NOT EXISTS idx_audit_event_type ON audit_logs(event_type);
CREATE INDEX IF NOT EXISTS idx_audit_device ON audit_logs(device_id);
CREATE INDEX IF NOT EXISTS idx_url_rules_policy ON url_rules(policy_id);
CREATE INDEX IF NOT EXISTS idx_file_rules_policy ON file_rules(policy_id);

-- Insert default admin user (password: Admin@Enterprise2024!)
--$2a$10$OCzQVlHho/wr75X9oReVtu8zYEKULK5jAeHHcmeBudvNJf4gxWqMu
INSERT INTO users (id, email, username, display_name, password_hash, roles, is_active, created_at)
VALUES (
    uuid_generate_v4(),
    'admin@enterprise.local',
    'admin',
    'System Administrator',
    '$2a$12$LQv3c1yqBWVHxkd0LHAkCOYz6TtxMQJqhN8/X4.VTtYA.qGZvKG6G',
    ARRAY['super_admin'],
    true,
    NOW()
)
ON CONFLICT (email) DO NOTHING;

-- Insert default settings
INSERT INTO settings (id, audit_retention_days, max_login_attempts, lockout_duration_minutes)
VALUES (uuid_generate_v4(), 90, 5, 30)
ON CONFLICT DO NOTHING;
