# Architecture Documentation

## System Overview

The Enterprise Browser Security Platform is a distributed system designed to protect enterprise endpoints through browser-based security policies.

## Components

### 1. Browser Extension (Manifest V3)
- **Service Worker**: Background policy enforcement, WebSocket communication
- **Content Scripts**: File upload/download monitoring, DOM manipulation
- **Popup**: Quick status view for users
- **Options Page**: Configuration and detailed status

### 2. Backend API (Go + Echo)
- **REST API**: HTTP endpoints for CRUD operations
- **WebSocket**: Real-time policy push to extensions
- **JWT Auth**: Stateless authentication
- **Rate Limiting**: Redis-based request throttling

### 3. Admin Dashboard (React + TypeScript)
- **Real-time Updates**: WebSocket connection for live data
- **Policy Editor**: Visual rule creation
- **Reporting**: Charts and statistics
- **Device Management**: Remote device control

### 4. Data Layer
- **PostgreSQL**: Primary data store
- **Redis**: Cache, sessions, rate limiting
- **Offline Cache**: Extension local storage

## Data Flow

### Policy Sync Flow
```
Admin Dashboard → API → PostgreSQL
                          ↓
                    WebSocket Broadcast
                          ↓
              Extension Service Worker
                          ↓
                    Local Cache
                          ↓
              Content Script Enforcement
```

### URL Validation Flow
```
User Navigates to URL
        ↓
Extension Intercepts
        ↓
Local Policy Check
        ↓
    ┌──┴──┐
  Block  Allow
    ↓      ↓
Blocked  Server
 Page    Validation
            ↓
         Log Event
```

## Security Model

### Authentication
- JWT access tokens (15 min expiry)
- Refresh tokens (7 day expiry)
- Bcrypt password hashing (cost 12)
- Account lockout after 5 failed attempts

### Authorization
- Role-based access control
- Permission matrix:
  - super_admin: Full access
  - admin: All except system settings
  - operator: Devices, policies, audit
  - viewer: Read-only access

### Data Protection
- HTTPS everywhere
- SQL injection prevention (GORM)
- XSS protection (CSP headers)
- Input validation
- Audit logging of all actions

## Scalability

### Horizontal Scaling
- Stateless API servers
- Shared Redis session store
- PostgreSQL read replicas
- CDN for static assets

### Performance Targets
- URL validation: < 10ms (local)
- Policy sync: < 500ms
- Dashboard load: < 2s
- WebSocket latency: < 100ms

## Deployment

### Docker Architecture
```
┌─────────────────────────────────────────┐
│              Nginx (80/443)              │
│         SSL Termination, Routing          │
└─────────────────────────────────────────┘
                   │
    ┌──────────────┼──────────────┐
    ▼              ▼              ▼
┌────────┐   ┌────────┐   ┌────────────┐
│Frontend │   │Backend │   │ PostgreSQL │
│(React)  │   │(Go)    │   │(Primary)   │
│Port 3000│   │Port 8080│  │Port 5432  │
└────────┘   └────────┘   └────────────┘
                                │
                         ┌────────────┐
                         │   Redis    │
                         │Port 6379   │
                         └────────────┘
```

### High Availability
- Multiple backend instances
- Database replication
- Redis clustering
- Load balancer health checks

## Monitoring

### Metrics
- Request latency (p50, p95, p99)
- Error rates
- Active WebSocket connections
- Policy sync frequency
- Blocked URL counts

### Alerts
- High error rate (> 1%)
- Slow response time (> 2s)
- Database connection failures
- Redis downtime
- Certificate expiry
