export interface User {
  id: string;
  email: string;
  username: string;
  display_name: string;
  roles: string[];
  department_id?: string;
  is_active: boolean;
  last_login_at?: string;
  created_at: string;
}

export interface Device {
  id: string;
  device_uuid: string;
  hostname: string;
  username: string;
  ad_username: string;
  status: string;
  ip_address: string;
  last_seen_at?: string;
  registered_at: string;
  is_compliant: boolean;
}

export interface Policy {
  id: string;
  name: string;
  description: string;
  priority: number;
  is_active: boolean;
  is_global: boolean;
  url_rules: URLRule[];
  file_rules: FileRule[];
  created_at: string;
}

export interface URLRule {
  id: string;
  policy_id: string;
  rule_type: string;
  pattern: string;
  action: string;
  category: string;
  is_regex: boolean;
  is_wildcard: boolean;
  priority: number;
  is_active: boolean;
}

export interface FileRule {
  id: string;
  policy_id: string;
  rule_type: string;
  action: string;
  file_extensions: string[];
  mime_types: string[];
  max_file_size: number;
  url_pattern: string;
  is_active: boolean;
}

export interface Department {
  id: string;
  name: string;
  description: string;
  parent_id?: string;
  is_active: boolean;
}

export interface AuditLog {
  id: string;
  event_type: string;
  severity: string;
  hostname: string;
  username: string;
  url: string;
  action: string;
  result: string;
  timestamp: string;
}

export interface DashboardStats {
  total_devices: number;
  active_devices: number;
  blocked_urls_24h: number;
  total_policies: number;
}
