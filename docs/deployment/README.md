# Deployment Guide

## Prerequisites

### System Requirements
- Docker 24.0+
- Docker Compose 2.20+
- 4GB RAM minimum (8GB recommended)
- 50GB disk space
- Linux/Windows Server 2019+

### Network Requirements
- Port 80/443 (HTTP/HTTPS)
- Port 8080 (API - internal)
- Port 5432 (PostgreSQL - internal)
- Port 6379 (Redis - internal)
- Outbound HTTPS for AD integration

## Installation

### Step 1: Prepare Environment

```bash
# Create project directory
mkdir -p /opt/enterprise-browser-security
cd /opt/enterprise-browser-security

# Copy project files
# (Extract ZIP or clone repository)
```

### Step 2: Configure Environment

```bash
# Edit environment variables
nano backend/.env

# Required changes:
# - Change all default passwords
# - Set correct AD server URL
# - Configure SSL certificates
# - Set production domain names
```

### Step 3: Start Services

```bash
# Start all services
docker-compose up -d

# Verify services are running
docker-compose ps

# Check logs
docker-compose logs -f backend
```

### Step 4: Initialize Database

```bash
# Run migrations (auto-run on first start)
docker-compose exec backend ./server -migrate

# Verify database
docker-compose exec postgres psql -U enterprise_sec -d enterprise_browser_security -c "\dt"
```

### Step 5: Configure SSL

```bash
# Place certificates in nginx/ssl/
cp your-cert.pem nginx/ssl/cert.pem
cp your-key.pem nginx/ssl/key.pem

# Update nginx/nginx.conf with your domain
# Restart nginx
docker-compose restart nginx
```

### Step 6: Deploy Extension

```bash
# Build extension
cd extension
npm run build

# Distribute to users:
# Option 1: Chrome Web Store (public)
# Option 2: Enterprise policy (private)
# Option 3: Manual installation (development)
```

## Chrome Enterprise Deployment

### Group Policy Configuration

1. **Enable Extension Installation**
   ```
   Computer Configuration > Administrative Templates > 
   Google Chrome > Extensions > Configure extension installation whitelist
   ```

2. **Force Install Extension**
   ```
   Computer Configuration > Administrative Templates > 
   Google Chrome > Extensions > Configure force-installed apps and extensions
   ```

3. **Extension Settings**
   ```json
   {
     "3rdparty": {
       "extensions": {
         "YOUR_EXTENSION_ID": {
           "server_url": "https://api.enterprise.local/api/v1"
         }
       }
     }
   }
   ```

### Registry Configuration (Windows)

```powershell
# Enable extension
New-Item -Path "HKLM:\SOFTWARE\Policies\Google\Chrome\ExtensionInstallForcelist" -Force
Set-ItemProperty -Path "HKLM:\SOFTWARE\Policies\Google\Chrome\ExtensionInstallForcelist" -Name "1" -Value "YOUR_EXTENSION_ID;https://clients2.google.com/service/update2/crx"

# Configure extension settings
New-Item -Path "HKLM:\SOFTWARE\Policies\Google\Chromerdparty\extensions\YOUR_EXTENSION_ID\policy" -Force
Set-ItemProperty -Path "HKLM:\SOFTWARE\Policies\Google\Chromerdparty\extensions\YOUR_EXTENSION_ID\policy" -Name "server_url" -Value "https://api.enterprise.local/api/v1"
```

## Backup & Recovery

### Database Backup

```bash
# Automated daily backup
docker-compose exec postgres pg_dump -U enterprise_sec enterprise_browser_security > backup_$(date +%Y%m%d).sql

# Restore from backup
docker-compose exec -T postgres psql -U enterprise_sec enterprise_browser_security < backup_20240115.sql
```

### Redis Backup

```bash
# Backup Redis data
docker-compose exec redis redis-cli BGSAVE

# Copy dump.rdb from container
docker cp ebs-redis:/data/dump.rdb ./redis-backup.rdb
```

## Troubleshooting

### Common Issues

**Backend won't start:**
```bash
# Check logs
docker-compose logs backend

# Verify database connection
docker-compose exec backend nc -zv postgres 5432

# Check Redis
docker-compose exec backend nc -zv redis 6379
```

**Extension not connecting:**
- Verify server URL in extension settings
- Check CORS configuration
- Ensure HTTPS certificate is valid
- Verify firewall rules

**Policy not syncing:**
- Check WebSocket connection status
- Verify device registration
- Check Redis connectivity
- Review backend logs

## Maintenance

### Regular Tasks

| Task | Frequency | Command |
|------|-----------|---------|
| Update images | Weekly | `docker-compose pull && docker-compose up -d` |
| Clean logs | Daily | `docker system prune -f` |
| Database backup | Daily | `pg_dump` |
| Audit cleanup | Monthly | API call or SQL |
| Certificate renewal | As needed | Manual or automated |

### Monitoring Commands

```bash
# Resource usage
docker stats

# Database connections
docker-compose exec postgres psql -U enterprise_sec -c "SELECT count(*) FROM pg_stat_activity;"

# Redis memory
docker-compose exec redis redis-cli INFO memory

# Backend health
curl http://localhost:8080/health
```
