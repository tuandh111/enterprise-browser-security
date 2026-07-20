# API Documentation

## Enterprise Browser Security API v1.0.0

Base URL: `https://api.enterprise.local/api/v1`

### Authentication

All protected endpoints require a Bearer token in the Authorization header:
```
Authorization: Bearer <access_token>
```

### Response Format

All responses follow this structure:
```json
{
  "data": {},
  "total": 0,
  "page": 1,
  "limit": 20
}
```

Error responses:
```json
{
  "error": "error message"
}
```

### Status Codes

| Code | Meaning |
|------|---------|
| 200 | OK |
| 201 | Created |
| 400 | Bad Request |
| 401 | Unauthorized |
| 403 | Forbidden |
| 404 | Not Found |
| 429 | Too Many Requests |
| 500 | Internal Server Error |

## Endpoints

### Auth

#### POST /auth/login
Authenticate user and return JWT tokens.

**Request:**
```json
{
  "username": "admin",
  "password": "Admin@Enterprise2024!"
}
```

**Response:**
```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIs...",
  "refresh_token": "eyJhbGciOiJIUzI1NiIs...",
  "token_type": "Bearer",
  "expires_in": 900,
  "user": {
    "id": "uuid",
    "email": "admin@enterprise.local",
    "username": "admin",
    "roles": ["super_admin"]
  }
}
```

### Devices

#### GET /devices
List all managed devices.

**Query Parameters:**
- `page` (int): Page number (default: 1)
- `limit` (int): Items per page (default: 20)
- `status` (string): Filter by status

**Response:**
```json
{
  "data": [
    {
      "id": "uuid",
      "device_uuid": "device-uuid",
      "hostname": "PC-001",
      "username": "john.doe",
      "status": "active",
      "last_seen_at": "2024-01-15T10:30:00Z"
    }
  ],
  "total": 100,
  "page": 1,
  "limit": 20
}
```

#### POST /devices
Register a new device.

**Request:**
```json
{
  "device_uuid": "unique-device-id",
  "hostname": "PC-001",
  "username": "john.doe",
  "ad_username": "john.doe",
  "ad_groups": ["Domain Users"],
  "os_version": "Windows 11",
  "browser_version": "Chrome 120",
  "extension_version": "1.0.0",
  "ip_address": "192.168.1.100",
  "mac_address": "00:11:22:33:44:55"
}
```

### Policies

#### GET /policies
List all security policies.

#### POST /policies
Create a new policy.

**Request:**
```json
{
  "name": "Block Social Media",
  "description": "Prevent access to social media sites",
  "priority": 100,
  "is_global": true,
  "ad_groups": ["All Users"]
}
```

#### POST /policies/:id/assign
Assign policy to device.

**Request:**
```json
{
  "device_id": "device-uuid"
}
```

### URL Rules

#### POST /url-rules
Create URL filtering rule.

**Request:**
```json
{
  "policy_id": "policy-uuid",
  "rule_type": "blacklist",
  "pattern": "facebook.com",
  "action": "block",
  "category": "social_media",
  "is_wildcard": true,
  "block_message": "Social media is blocked by company policy"
}
```

### File Rules

#### POST /file-rules
Create file control rule.

**Request:**
```json
{
  "policy_id": "policy-uuid",
  "rule_type": "upload",
  "action": "block",
  "file_extensions": [".exe", ".zip"],
  "max_file_size": 10485760,
  "block_message": "Executable files are not allowed"
}
```

### Extension Endpoints

#### POST /extension/validate-url
Validate URL access from extension.

**Request:**
```json
{
  "device_uuid": "device-uuid",
  "url": "https://example.com",
  "hostname": "PC-001",
  "username": "john.doe"
}
```

**Response:**
```json
{
  "allowed": false,
  "action": "block",
  "message": "This site is blocked by company policy",
  "category": "restricted"
}
```

#### POST /extension/validate-file
Validate file operation from extension.

**Request:**
```json
{
  "device_uuid": "device-uuid",
  "url": "https://example.com/upload",
  "file_name": "document.exe",
  "file_size": 1024000,
  "file_type": "application/x-msdownload",
  "operation": "upload"
}
```

### WebSocket

Connect to `/api/v1/ws` for real-time updates.

**Messages:**
```json
{
  "type": "policy_update",
  "payload": {
    "policy_id": "uuid",
    "action": "updated"
  }
}
```

### Audit Logs

#### GET /audit-logs
Query audit logs.

**Query Parameters:**
- `page` (int)
- `limit` (int)
- `event_type` (string)
- `severity` (string)
- `start_date` (ISO 8601)
- `end_date` (ISO 8601)

#### GET /audit-logs/export
Export audit logs.

**Query Parameters:**
- `format`: csv or json

### Reports

#### GET /reports/dashboard
Get dashboard statistics.

**Response:**
```json
{
  "device_stats": {
    "active": 450,
    "inactive": 30,
    "blocked": 5
  },
  "recent_events": [...],
  "audit_24h": {
    "total_events": 1500,
    "events_by_type": [...]
  }
}
```
