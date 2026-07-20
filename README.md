# Enterprise Browser Security Platform

A production-ready enterprise browser security platform for managing 500+ Windows endpoints with centralized URL filtering, file control, device management, and real-time policy enforcement.

## 🏗️ Architecture

```
┌─────────────────┐     ┌─────────────────┐     ┌─────────────────┐
│   Chrome/Edge   │     │   React Admin   │     │   Nginx Proxy   │
│   Extension     │◄───►│   Dashboard     │◄───►│   (Reverse)     │
│   (Manifest V3) │     │   (Port 3000)   │     │   (Port 80/443) │
└────────┬────────┘     └─────────────────┘     └────────┬────────┘
         │                                              │
         │ WebSocket/HTTPS                              │
         ▼                                              ▼
┌─────────────────────────────────────────────────────────────────┐
│                        Go Backend (Echo)                         │
│                     API Server (Port 8080)                       │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐  ┌─────────┐  │
│  │   Auth      │  │   Policy    │  │   Device    │  │  Audit  │  │
│  │  (JWT)      │  │   Engine    │  │  Manager    │  │  Logger │  │
│  └─────────────┘  └─────────────┘  └─────────────┘  └─────────┘  │
└─────────────────────────────────────────────────────────────────┘
         │                              │
         ▼                              ▼
┌─────────────────┐           ┌─────────────────┐
│    PostgreSQL   │           │     Redis       │
│   (Port 5432)   │           │   (Port 6379)   │
│  ┌───────────┐  │           │  ┌───────────┐  │
│  │  Users    │  │           │  │   Cache   │  │
│  │  Devices  │  │           │  │  Sessions │  │
│  │  Policies │  │           │  │  Rate Lim │  │
│  │  Audit    │  │           │  └───────────┘  │
│  └───────────┘  │           └─────────────────┘
└─────────────────┘
```

## 🚀 Quick Start

### Prerequisites
- Docker & Docker Compose
- Go 1.21+ (for local development)
- Node.js 20+ (for frontend development)

### Option 1: Docker Deployment (Recommended)

```bash
# Clone and enter directory
cd enterprise-browser-security

# Start all services
docker-compose up -d --build

# Access the services:
# Dashboard: http://localhost
# API: http://localhost/api/v1
# Swagger: http://localhost/swagger/index.html
# PostgreSQL: localhost:5432
# Redis: localhost:6379
```

### Option 2: Local Development

**Backend:**
```bash
cd backend

# Install dependencies
go mod download

# Set environment variables (or copy .env)
cp .env.example .env

# Run migrations and start server
go run ./cmd/server
```

**Frontend:**
```bash
cd frontend
npm install
npm run dev
```

**Extension:**
```bash
cd extension
npm install
npm run build

# Load extension in Chrome:
# 1. Open chrome://extensions
# 2. Enable "Developer mode"
# 3. Click "Load unpacked"
# 4. Select the extension/dist folder
```

## 📁 Project Structure

```
enterprise-browser-security/
├── backend/                    # Go Backend API
│   ├── cmd/server/            # Main entry point
│   ├── internal/
│   │   ├── config/            # Configuration
│   │   ├── domain/            # Domain models
│   │   ├── repository/        # Data access layer
│   │   ├── usecase/           # Business logic
│   │   ├── delivery/
│   │   │   ├── http/          # HTTP handlers & middleware
│   │   │   └── websocket/     # WebSocket hub
│   │   └── logger/            # Structured logging
│   ├── pkg/
│   │   ├── jwt/               # JWT token management
│   │   └── adclient/          # Active Directory client
│   ├── migrations/            # SQL migrations
│   └── Dockerfile
│
├── frontend/                   # React Admin Dashboard
│   ├── src/
│   │   ├── components/        # UI components
│   │   ├── pages/             # Page components
│   │   ├── services/          # API services
│   │   ├── store/             # Zustand state management
│   │   ├── types/             # TypeScript types
│   │   └── styles/            # Tailwind CSS
│   └── Dockerfile
│
├── extension/                  # Chrome/Edge Extension (MV3)
│   ├── src/
│   │   ├── background/        # Service worker
│   │   ├── content/           # Content scripts
│   │   ├── popup/             # Popup UI
│   │   ├── options/           # Options page
│   │   └── types/             # TypeScript types
│   ├── manifest.json
│   └── blocked.html
│
├── docker/                     # Docker configurations
├── nginx/                      # Nginx reverse proxy
├── docker-compose.yml
└── Makefile
```

## 🔐 Default Credentials

| Role | Username | Password |
|------|----------|----------|
| Super Admin | admin | Admin@Enterprise2024! |

## 🔧 Configuration

### Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `SERVER_HOST` | API server host | 0.0.0.0 |
| `SERVER_PORT` | API server port | 8080 |
| `DB_HOST` | PostgreSQL host | localhost |
| `DB_PORT` | PostgreSQL port | 5432 |
| `DB_USER` | Database user | enterprise_sec |
| `DB_PASSWORD` | Database password | SecureP@ssw0rd!2024 |
| `REDIS_HOST` | Redis host | localhost |
| `REDIS_PORT` | Redis port | 6379 |
| `JWT_SECRET` | JWT signing secret | (see .env) |
| `AD_ENABLED` | Enable Active Directory | false |
| `AD_SERVER` | LDAP server URL | ldap://dc.enterprise.local |

## 📡 API Endpoints

### Authentication
- `POST /api/v1/auth/login` - User login
- `POST /api/v1/auth/refresh` - Refresh token
- `POST /api/v1/auth/logout` - User logout

### Devices
- `GET /api/v1/devices` - List devices
- `GET /api/v1/devices/:id` - Get device
- `POST /api/v1/devices` - Register device
- `PUT /api/v1/devices/:id` - Update device
- `DELETE /api/v1/devices/:id` - Delete device
- `POST /api/v1/devices/:id/sync` - Sync policies

### Policies
- `GET /api/v1/policies` - List policies
- `POST /api/v1/policies` - Create policy
- `PUT /api/v1/policies/:id` - Update policy
- `DELETE /api/v1/policies/:id` - Delete policy
- `POST /api/v1/policies/:id/activate` - Activate policy
- `POST /api/v1/policies/:id/deactivate` - Deactivate policy

### Extension
- `POST /api/v1/extension/register` - Register device
- `POST /api/v1/extension/heartbeat` - Device heartbeat
- `GET /api/v1/extension/policy/:deviceId` - Get policies
- `POST /api/v1/extension/validate-url` - Validate URL
- `POST /api/v1/extension/validate-file` - Validate file
- `GET /api/v1/ws` - WebSocket for real-time updates

## 🛡️ Security Features

- **JWT Authentication** with refresh tokens
- **Role-Based Access Control** (RBAC)
- **Rate Limiting** per IP address
- **HTTPS Communication** enforced
- **Active Directory Integration** (LDAP)
- **Tamper Protection** with offline policy cache
- **Audit Logging** of all security events
- **Bcrypt Password Hashing** (cost 12)
- **SQL Injection Prevention** via GORM parameterized queries
- **XSS Protection** via Content Security Policy

## 📊 Features

### URL Filtering
- Blacklist/Whitelist with wildcard and regex support
- Category-based blocking
- Custom block messages per rule
- Real-time policy updates via WebSocket

### File Control
- Block/Allow file uploads and downloads
- Extension-based filtering (.exe, .zip, etc.)
- MIME type validation
- File size limits
- Per-URL policy rules

### Device Management
- UUID-based device registration
- Windows hostname and username tracking
- AD group membership
- Compliance status monitoring
- Offline policy caching

### Reporting
- Dashboard with real-time statistics
- Device status reports
- Security event reports
- Compliance reports
- CSV/JSON export

## 🧪 Testing

```bash
# Run backend tests
cd backend
go test ./...

# Run with coverage
go test -cover ./...
```

## 📦 Deployment

### Production Checklist

1. Change all default passwords in `.env`
2. Enable HTTPS with valid SSL certificates
3. Configure Active Directory settings
4. Set up proper firewall rules
5. Enable database backups
6. Configure log rotation
7. Set up monitoring (Prometheus/Grafana)
8. Configure email alerts

### Scaling

For 500+ endpoints:
- Use PostgreSQL connection pooling (configured)
- Enable Redis clustering for session storage
- Deploy multiple backend instances behind load balancer
- Use CDN for static assets
- Monitor WebSocket connection limits

## 📄 License

Enterprise License - For internal use only.

## 🤝 Support

For support, contact the Enterprise Security Team at security@enterprise.local.

docker logs -f ebs-backend

Invoke-RestMethod -Uri http://localhost:8080/api/v1/auth/login -Method POST -Body '{"username":"admin","password":"Admin@Enterprise2024!"}' -ContentType "application/json"

cd D:\Software\Github\enterprise-browser-security
docker-compose down -v
docker rm -f ebs-backend ebs-frontend ebs-nginx ebs-postgres ebs-redis 2>$null
docker volume rm enterprise-browser-security_postgres_data enterprise-browser-security_redis_data 2>$null
docker volume prune -f
docker rmi -f enterprise-browser-security-backend enterprise-browser-security-frontend 2>$null
docker-compose up -d --build
Start-Sleep -Seconds 30
docker-compose ps
