# Deployment Guide

This guide covers deployment, operations, monitoring, and troubleshooting for the clwd API server.

## Table of Contents

- [Architecture Overview](#architecture-overview)
- [Automated Deployment](#automated-deployment)
- [Manual Deployment](#manual-deployment)
- [Monitoring](#monitoring)
- [Rollback Procedures](#rollback-procedures)
- [Database Management](#database-management)
- [Secrets Management](#secrets-management)
- [Troubleshooting](#troubleshooting)

---

## Architecture Overview

### Infrastructure

The clwd API runs on a single Hetzner cx22 VPS (2 vCPU, 4GB RAM, €5/month) at api.clwd.ai.

**Components:**
- **Application Server**: Go binary (`clwd-api`) running as systemd service
- **Process Manager**: systemd (`clwd-api.service`)
- **Reverse Proxy**: Caddy (automatic HTTPS with Let's Encrypt)
- **Database**: SQLite at `/opt/clwd/clwd.db`
- **Backups**: Daily automated backups to `/opt/clwd/backups/`
- **Operating System**: Ubuntu 24.04 LTS

### Directory Structure

```
/opt/clwd/                  # Application directory (owned by clwd user)
├── clwd-api               # Current binary
├── clwd-api.backup        # Previous binary (for rollback)
├── clwd.db               # SQLite database
└── backups/              # Daily database backups
    └── clwd-YYYYMMDD.db  # Backup files (7-day retention)

/etc/clwd/                 # Configuration directory (700 permissions)
└── .env                  # Environment variables and secrets

/etc/systemd/system/       # Systemd service
└── clwd-api.service      # Service unit file

/etc/caddy/               # Caddy configuration
└── Caddyfile            # Reverse proxy config
```

### Network Flow

```
Internet → api.clwd.ai:443 (HTTPS)
    ↓
Caddy (reverse proxy + TLS termination)
    ↓
localhost:8080 (clwd-api)
    ↓
SQLite database
```

### API Endpoints

**Public (no authentication):**
- `GET /healthz` - Health check endpoint
- `GET /version` - API version information
- `POST /auth/register` - User registration
- `POST /auth/login` - User authentication

**Bootstrap (token-authenticated):**
- `GET /bootstrap/{token}` - Get bootstrap script
- `POST /bootstrap/{token}/complete` - Report bootstrap completion

**API v1 (JWT-authenticated):**
- `POST /v1/projects/init` - Initialize new project
- `GET /v1/projects` - List user projects
- `GET /v1/projects/{id}` - Get project details
- `GET /v1/projects/{id}/status` - Get project status
- `POST /v1/projects/{id}/destroy` - Destroy project
- `GET /v1/projects/{id}/logs` - Get project logs

---

## Automated Deployment

Deployments happen automatically via GitHub Actions on push to main branch when API-related files change.

### Deployment Workflow

**Trigger:** Push to main branch with changes to:
- `api/**`
- `.github/workflows/deploy-api.yml`
- `infra/scripts/deploy.sh`

**Steps:**
1. **Build Phase**
   - Checkout code
   - Setup Go 1.23
   - Run all tests (`go test -v ./...`)
   - Build Linux AMD64 binary with CGO enabled

2. **Deployment Phase**
   - Setup SSH authentication with deploy key
   - Create backup of current binary
   - Stop systemd service
   - Upload new binary via SCP
   - Set executable permissions
   - Start systemd service

3. **Validation Phase**
   - Wait for service startup (3 seconds)
   - Run health check (10 attempts, 3 seconds apart)
   - If healthy: deployment succeeds
   - If unhealthy: automatic rollback to previous binary

**Downtime:** Approximately 3-5 seconds during binary swap

**Monitoring:** View deployment status at:
- GitHub Actions: `https://github.com/[org]/clwd/actions`
- Workflow badge in README.md

### GitHub Secrets Required

Configure in repository Settings → Secrets and variables → Actions:

- `DEPLOY_SSH_KEY`: Private SSH key for clwd@api.clwd.ai

---

## Manual Deployment

Use manual deployment when:
- Automated deployment fails
- Testing deployment changes
- Emergency hotfix deployment

### Prerequisites

```bash
# Ensure you have SSH access
ssh clwd@api.clwd.ai

# Ensure deploy key is configured
ssh-add ~/.ssh/clwd-deploy-key
```

### Quick Manual Deploy

```bash
# Build the binary
cd api
CGO_ENABLED=1 GOOS=linux GOARCH=amd64 go build -o clwd-api .

# Deploy using the script
cd ..
./infra/scripts/deploy.sh api/clwd-api api.clwd.ai
```

The deploy script automatically:
- Creates backup of current binary
- Stops the service
- Uploads new binary
- Restarts the service
- Runs health checks
- Rolls back on failure

### Manual Step-by-Step Deploy

For maximum control:

```bash
# 1. Build binary locally
cd api
CGO_ENABLED=1 GOOS=linux GOARCH=amd64 go build -o clwd-api .

# 2. SSH to server
ssh clwd@api.clwd.ai

# 3. Backup current binary
cp /opt/clwd/clwd-api /opt/clwd/clwd-api.backup

# 4. Stop service (from server)
sudo systemctl stop clwd-api

# 5. Upload binary (from local machine)
scp api/clwd-api clwd@api.clwd.ai:/opt/clwd/clwd-api

# 6. Set permissions (from server)
chmod +x /opt/clwd/clwd-api

# 7. Start service
sudo systemctl start clwd-api

# 8. Check status
sudo systemctl status clwd-api

# 9. Test health check
curl https://api.clwd.ai/healthz
```

### Initial Server Setup

For provisioning a new server from scratch, see `infra/README.md` for complete setup instructions including:
- User creation
- Directory structure
- Dependency installation
- Systemd service setup
- Caddy configuration
- SSH key configuration
- Backup automation

---

## Monitoring

### Service Status

Check if the service is running:

```bash
ssh clwd@api.clwd.ai
sudo systemctl status clwd-api
```

Expected output:
```
● clwd-api.service - clwd API Server
     Loaded: loaded (/etc/systemd/system/clwd-api.service; enabled)
     Active: active (running) since ...
```

### Real-Time Logs

Follow logs in real-time:

```bash
ssh clwd@api.clwd.ai
sudo journalctl -u clwd-api -f
```

View last 100 log entries:

```bash
sudo journalctl -u clwd-api -n 100
```

View logs for specific time range:

```bash
# Today's logs
sudo journalctl -u clwd-api --since today

# Last hour
sudo journalctl -u clwd-api --since "1 hour ago"

# Specific date range
sudo journalctl -u clwd-api --since "2025-10-13 00:00:00" --until "2025-10-13 23:59:59"
```

### Health Checks

**External health check:**
```bash
curl -i https://api.clwd.ai/healthz
```

Expected response:
```
HTTP/2 200 OK
Content-Type: application/json

{"status":"healthy"}
```

**Internal health check (from server):**
```bash
ssh clwd@api.clwd.ai
curl http://localhost:8080/healthz
```

**Check API version:**
```bash
curl https://api.clwd.ai/version
```

### Resource Usage

Check memory and CPU usage:

```bash
ssh clwd@api.clwd.ai

# Process information
ps aux | grep clwd-api

# System resources
htop

# Disk usage
df -h /opt/clwd
du -sh /opt/clwd/*
```

### Database Statistics

Check database size and table counts:

```bash
ssh clwd@api.clwd.ai

# Database file size
ls -lh /opt/clwd/clwd.db

# Table information
sqlite3 /opt/clwd/clwd.db "SELECT name FROM sqlite_master WHERE type='table';"

# Row counts
sqlite3 /opt/clwd/clwd.db "
  SELECT 'users', COUNT(*) FROM users
  UNION ALL
  SELECT 'projects', COUNT(*) FROM projects
  UNION ALL
  SELECT 'bootstrap_tokens', COUNT(*) FROM bootstrap_tokens;
"
```

### Caddy Status

Check reverse proxy status:

```bash
ssh clwd@api.clwd.ai
sudo systemctl status caddy

# Validate Caddy configuration
sudo caddy validate --config /etc/caddy/Caddyfile

# Check TLS certificates
sudo caddy list-modules | grep tls
```

### Automated Monitoring

For production, consider setting up:

**Health check monitoring:**
- External: UptimeRobot, StatusCake, or Pingdom
- Configure alerts for `/healthz` endpoint failures

**Log aggregation:**
- Ship logs to external service (e.g., Papertrail, Logtail)
- Configure systemd journal remote logging

**Metrics collection:**
- Prometheus + Grafana
- Node Exporter for system metrics
- Custom application metrics

---

## Rollback Procedures

### Automatic Rollback

The deployment script automatically rolls back if health checks fail after deployment. No manual intervention required.

### Manual Rollback

If you need to manually rollback to the previous version:

**Quick rollback:**
```bash
ssh clwd@api.clwd.ai
sudo systemctl stop clwd-api
mv /opt/clwd/clwd-api.backup /opt/clwd/clwd-api
sudo systemctl start clwd-api

# Verify
curl https://api.clwd.ai/healthz
```

**Rollback to specific backup:**
```bash
ssh clwd@api.clwd.ai

# List available backups
ls -lth /opt/clwd/*.backup

# Stop service
sudo systemctl stop clwd-api

# Restore specific backup
cp /opt/clwd/clwd-api.backup.TIMESTAMP /opt/clwd/clwd-api

# Start service
sudo systemctl start clwd-api

# Monitor logs
sudo journalctl -u clwd-api -f
```

### Rollback with Database Restore

If a deployment requires rolling back both code and database:

```bash
ssh clwd@api.clwd.ai

# Stop service
sudo systemctl stop clwd-api

# Restore binary
mv /opt/clwd/clwd-api.backup /opt/clwd/clwd-api

# Restore database
cp /opt/clwd/backups/clwd-20251012.db /opt/clwd/clwd.db

# Start service
sudo systemctl start clwd-api

# Verify
curl https://api.clwd.ai/healthz
sudo journalctl -u clwd-api -n 50
```

### Emergency Procedures

**Service won't start after rollback:**
```bash
# Check logs for errors
sudo journalctl -u clwd-api -n 100

# Verify binary permissions
ls -la /opt/clwd/clwd-api
chmod +x /opt/clwd/clwd-api

# Verify .env file
ls -la /etc/clwd/.env

# Try starting manually for detailed errors
sudo -u clwd /opt/clwd/clwd-api
```

**Database corruption:**
```bash
# Check database integrity
sqlite3 /opt/clwd/clwd.db "PRAGMA integrity_check;"

# If corrupted, restore from backup
sudo systemctl stop clwd-api
cp /opt/clwd/backups/clwd-20251012.db /opt/clwd/clwd.db
sudo systemctl start clwd-api
```

---

## Database Management

### Backups

**Automated daily backups:**
- Run at 2:00 AM UTC via cron
- Stored in `/opt/clwd/backups/`
- Filename format: `clwd-YYYYMMDD.db`
- Retention: 7 days (older backups automatically deleted)

**Verify backup schedule:**
```bash
ssh clwd@api.clwd.ai
crontab -u clwd -l
```

Expected:
```
0 2 * * * sqlite3 /opt/clwd/clwd.db ".backup /opt/clwd/backups/clwd-$(date +\%Y\%m\%d).db" && find /opt/clwd/backups -name "clwd-*.db" -mtime +7 -delete
```

### Manual Backup

Create a manual backup:

```bash
ssh clwd@api.clwd.ai

# Timestamped backup
sqlite3 /opt/clwd/clwd.db ".backup /opt/clwd/backups/clwd-manual-$(date +%Y%m%d-%H%M).db"

# Pre-deployment backup
sqlite3 /opt/clwd/clwd.db ".backup /opt/clwd/backups/clwd-before-deploy-$(date +%Y%m%d).db"

# List backups
ls -lh /opt/clwd/backups/
```

### Restore from Backup

**Steps:**

```bash
ssh clwd@api.clwd.ai

# 1. Stop the service
sudo systemctl stop clwd-api

# 2. Create backup of current database (safety)
cp /opt/clwd/clwd.db /opt/clwd/clwd.db.before-restore

# 3. List available backups
ls -lth /opt/clwd/backups/

# 4. Restore from backup
cp /opt/clwd/backups/clwd-20251012.db /opt/clwd/clwd.db

# 5. Verify database integrity
sqlite3 /opt/clwd/clwd.db "PRAGMA integrity_check;"

# 6. Start service
sudo systemctl start clwd-api

# 7. Test
curl https://api.clwd.ai/healthz
```

### Database Maintenance

**Check database size:**
```bash
ssh clwd@api.clwd.ai
ls -lh /opt/clwd/clwd.db
```

**Vacuum database (reclaim space):**
```bash
ssh clwd@api.clwd.ai
sudo systemctl stop clwd-api
sqlite3 /opt/clwd/clwd.db "VACUUM;"
sudo systemctl start clwd-api
```

**Analyze and optimize:**
```bash
sqlite3 /opt/clwd/clwd.db "ANALYZE;"
```

**Export data (for migration):**
```bash
# Export as SQL
sqlite3 /opt/clwd/clwd.db .dump > clwd-export.sql

# Export specific table as CSV
sqlite3 /opt/clwd/clwd.db -header -csv "SELECT * FROM users;" > users.csv
```

### Off-Site Backups

For production, implement off-site backups:

**Option 1: SCP to remote server**
```bash
# Add to cron after daily backup
scp /opt/clwd/backups/clwd-$(date +\%Y\%m\%d).db backup-server:/backups/clwd/
```

**Option 2: Object storage (S3/Backblaze B2)**
```bash
# Install AWS CLI or b2 CLI
# Add to cron after daily backup
aws s3 cp /opt/clwd/backups/clwd-$(date +\%Y\%m\%d).db s3://your-backup-bucket/clwd/
```

---

## Secrets Management

### Environment Variables

All secrets are stored in `/etc/clwd/.env` on the server.

**Required variables:**
```bash
HETZNER_TOKEN=your_hetzner_api_token
CLOUDFLARE_API_TOKEN=your_cloudflare_api_token
CLOUDFLARE_ZONE_ID=your_cloudflare_zone_id
CLWD_DOMAIN=clwd.ai
DB_PATH=/opt/clwd/clwd.db
LISTEN_ADDR=:8080
```

### Viewing Secrets

```bash
ssh root@api.clwd.ai
cat /etc/clwd/.env
```

**Security note:** Only root and the clwd user can access this file (600 permissions).

### Updating Secrets

**Steps:**

```bash
# 1. SSH as root
ssh root@api.clwd.ai

# 2. Edit .env file
vim /etc/clwd/.env

# 3. Verify permissions
chmod 600 /etc/clwd/.env
chown clwd:clwd /etc/clwd/.env

# 4. Restart service to load new secrets
systemctl restart clwd-api

# 5. Verify service started successfully
systemctl status clwd-api
journalctl -u clwd-api -n 20
```

### Secret Rotation

**Best practices:**
- Rotate API tokens every 90 days
- Use separate tokens for different environments
- Never commit secrets to git
- Don't store secrets in GitHub Actions (except deploy key)

**Rotating Hetzner token:**
1. Generate new token in Hetzner Cloud Console
2. Update `/etc/clwd/.env` on server
3. Restart service
4. Delete old token in Hetzner Console

**Rotating Cloudflare token:**
1. Generate new API token in Cloudflare Dashboard
2. Update `/etc/clwd/.env` on server
3. Restart service
4. Revoke old token in Cloudflare

### GitHub Deploy Key

The deploy key is stored as a GitHub Secret and used only for deployment.

**Rotating deploy key:**
```bash
# 1. Generate new key
ssh-keygen -t ed25519 -C "github-actions-deploy-new" -f ~/.ssh/clwd-deploy-key-new

# 2. Add public key to server
ssh-copy-id -i ~/.ssh/clwd-deploy-key-new.pub clwd@api.clwd.ai

# 3. Test new key
ssh -i ~/.ssh/clwd-deploy-key-new clwd@api.clwd.ai

# 4. Update GitHub Secret
# Go to: Repository Settings → Secrets → DEPLOY_SSH_KEY
# Paste content of ~/.ssh/clwd-deploy-key-new (private key)

# 5. Remove old key from server
ssh clwd@api.clwd.ai
# Edit ~/.ssh/authorized_keys and remove old key
```

---

## Troubleshooting

### Deployment Failures

**Symptom:** GitHub Actions deployment workflow fails

**Common causes:**

1. **Tests fail:**
   ```bash
   # Run tests locally
   cd api
   go test -v ./...
   ```

2. **Build fails:**
   ```bash
   # Test build locally
   cd api
   CGO_ENABLED=1 GOOS=linux GOARCH=amd64 go build -o clwd-api .
   ```

3. **SSH connection fails:**
   ```bash
   # Verify SSH access
   ssh -i ~/.ssh/clwd-deploy-key clwd@api.clwd.ai

   # Check server is reachable
   ping api.clwd.ai

   # Verify deploy key in GitHub Secrets
   # Settings → Secrets → DEPLOY_SSH_KEY
   ```

4. **Health check fails after deployment:**
   ```bash
   # SSH to server and check logs
   ssh clwd@api.clwd.ai
   sudo journalctl -u clwd-api -n 100

   # Test health endpoint locally
   curl http://localhost:8080/healthz

   # Check if service is running
   sudo systemctl status clwd-api
   ```

### Service Won't Start

**Symptom:** `systemctl start clwd-api` fails

**Troubleshooting steps:**

```bash
ssh clwd@api.clwd.ai

# 1. Check service status
sudo systemctl status clwd-api

# 2. Check logs for error messages
sudo journalctl -u clwd-api -n 100 --no-pager

# 3. Try running manually to see errors
sudo -u clwd /opt/clwd/clwd-api

# 4. Common issues to check:

# Missing .env file
ls -la /etc/clwd/.env

# Wrong permissions
ls -la /opt/clwd/clwd-api
chmod +x /opt/clwd/clwd-api

# Database permissions
ls -la /opt/clwd/clwd.db
chown clwd:clwd /opt/clwd/clwd.db

# Port already in use
sudo lsof -i :8080

# Disk full
df -h
```

### Database Issues

**Symptom:** Database errors in logs

**Database locked:**
```bash
# Check for processes using the database
lsof /opt/clwd/clwd.db

# Kill stale processes if needed
sudo systemctl stop clwd-api

# Restart service
sudo systemctl start clwd-api
```

**Database corruption:**
```bash
# Check integrity
sqlite3 /opt/clwd/clwd.db "PRAGMA integrity_check;"

# If corrupted, restore from backup
sudo systemctl stop clwd-api
cp /opt/clwd/backups/clwd-20251012.db /opt/clwd/clwd.db
sudo systemctl start clwd-api
```

**Missing tables:**
```bash
# Check schema
sqlite3 /opt/clwd/clwd.db ".tables"

# Expected: bootstrap_tokens  projects  users

# If tables missing, database was not initialized
# Restore from backup or reinitialize
```

### Caddy / HTTPS Issues

**Symptom:** Cannot access https://api.clwd.ai

**Troubleshooting:**

```bash
ssh clwd@api.clwd.ai

# 1. Check Caddy status
sudo systemctl status caddy

# 2. Check Caddy logs
sudo journalctl -u caddy -n 50

# 3. Validate Caddyfile
sudo caddy validate --config /etc/caddy/Caddyfile

# 4. Check if Caddy is listening
sudo netstat -tlnp | grep caddy

# 5. Test reverse proxy
curl http://localhost:8080/healthz
curl https://api.clwd.ai/healthz

# 6. Check TLS certificate
echo | openssl s_client -connect api.clwd.ai:443 -servername api.clwd.ai 2>/dev/null | openssl x509 -noout -dates

# 7. DNS resolution
dig api.clwd.ai +short
```

**Restart Caddy:**
```bash
sudo systemctl restart caddy
sudo systemctl status caddy
```

### DNS Problems

**Symptom:** api.clwd.ai doesn't resolve or points to wrong IP

**Check DNS:**
```bash
# From local machine
dig api.clwd.ai +short
nslookup api.clwd.ai

# Check propagation
dig @8.8.8.8 api.clwd.ai +short  # Google DNS
dig @1.1.1.1 api.clwd.ai +short  # Cloudflare DNS
```

**Verify server IP:**
```bash
# Get server IP
ssh clwd@api.clwd.ai "curl -s https://ifconfig.me"

# Compare with DNS
dig api.clwd.ai +short
```

**Fix DNS in Cloudflare:**
1. Log in to Cloudflare Dashboard
2. Select clwd.ai domain
3. DNS → Records
4. Verify A record: api.clwd.ai → server IP
5. Wait 1-5 minutes for propagation

### Performance Issues

**Symptom:** API is slow or unresponsive

**Check system resources:**
```bash
ssh clwd@api.clwd.ai

# CPU and memory
htop

# Disk I/O
iostat -x 1 5

# Network connections
netstat -an | grep :8080 | wc -l

# Check for resource limits
ulimit -a
```

**Check database performance:**
```bash
# Database size
ls -lh /opt/clwd/clwd.db

# Analyze query performance
sqlite3 /opt/clwd/clwd.db "ANALYZE;"

# Check for table locks
sqlite3 /opt/clwd/clwd.db ".timeout 1000"
```

**Application logs:**
```bash
# Look for slow queries or errors
sudo journalctl -u clwd-api -n 500 | grep -i "error\|slow\|timeout"
```

### High Memory Usage

**Check memory:**
```bash
ssh clwd@api.clwd.ai

# Overall memory
free -h

# Per process
ps aux --sort=-%mem | head -10

# clwd-api specifically
ps aux | grep clwd-api
```

**Restart service to free memory:**
```bash
sudo systemctl restart clwd-api
```

### Disk Space Issues

**Check disk usage:**
```bash
ssh clwd@api.clwd.ai

# Overall disk usage
df -h

# Directory sizes
du -sh /opt/clwd/*

# Large files
find /opt/clwd -type f -size +100M -exec ls -lh {} \;
```

**Clean up backups:**
```bash
# List backups by size
ls -lhS /opt/clwd/backups/

# Delete old backups (older than 7 days done automatically by cron)
# Manual cleanup if needed:
find /opt/clwd/backups/ -name "clwd-*.db" -mtime +7 -delete
```

### Log Files Growing

**Check journal size:**
```bash
journalctl --disk-usage

# Clean old logs (keep last 3 days)
sudo journalctl --vacuum-time=3d

# Limit journal size
sudo vim /etc/systemd/journald.conf
# Set: SystemMaxUse=500M
sudo systemctl restart systemd-journald
```

### Getting Help

**Collect diagnostic information:**
```bash
ssh clwd@api.clwd.ai

# Service status
sudo systemctl status clwd-api > /tmp/diagnostic.txt

# Recent logs
sudo journalctl -u clwd-api -n 200 >> /tmp/diagnostic.txt

# System info
uname -a >> /tmp/diagnostic.txt
free -h >> /tmp/diagnostic.txt
df -h >> /tmp/diagnostic.txt

# Network
curl -I https://api.clwd.ai/healthz >> /tmp/diagnostic.txt

# Download diagnostic file
exit
scp clwd@api.clwd.ai:/tmp/diagnostic.txt ./
```

**Check GitHub Actions logs:**
- Repository → Actions → Select failed workflow
- Click on failed job for detailed logs

**Contact points:**
- GitHub Issues: For bugs and feature requests
- GitHub Discussions: For questions and general help

---

## Appendix

### Quick Reference Commands

**Service Management:**
```bash
sudo systemctl start clwd-api      # Start service
sudo systemctl stop clwd-api       # Stop service
sudo systemctl restart clwd-api    # Restart service
sudo systemctl status clwd-api     # Check status
sudo systemctl enable clwd-api     # Enable on boot
```

**Logs:**
```bash
sudo journalctl -u clwd-api -f              # Follow logs
sudo journalctl -u clwd-api -n 100          # Last 100 lines
sudo journalctl -u clwd-api --since today   # Today's logs
```

**Health Checks:**
```bash
curl https://api.clwd.ai/healthz            # External
curl http://localhost:8080/healthz          # Internal
curl https://api.clwd.ai/version            # Version
```

**Database:**
```bash
sqlite3 /opt/clwd/clwd.db ".tables"                    # List tables
sqlite3 /opt/clwd/clwd.db ".schema"                    # Show schema
sqlite3 /opt/clwd/clwd.db "PRAGMA integrity_check;"    # Check integrity
sqlite3 /opt/clwd/clwd.db ".backup /tmp/backup.db"     # Create backup
```

**Deployment:**
```bash
./infra/scripts/deploy.sh api/clwd-api api.clwd.ai    # Deploy
ssh clwd@api.clwd.ai                                   # SSH to server
```

### File Locations

| Component | Location |
|-----------|----------|
| Binary | `/opt/clwd/clwd-api` |
| Database | `/opt/clwd/clwd.db` |
| Backups | `/opt/clwd/backups/` |
| Secrets | `/etc/clwd/.env` |
| Systemd Unit | `/etc/systemd/system/clwd-api.service` |
| Caddy Config | `/etc/caddy/Caddyfile` |
| Logs | `journalctl -u clwd-api` |

### Port Reference

| Port | Service | Description |
|------|---------|-------------|
| 80 | Caddy | HTTP (redirects to HTTPS) |
| 443 | Caddy | HTTPS (public) |
| 8080 | clwd-api | HTTP (localhost only) |

### Security Checklist

- [ ] SSH key-only authentication (no password)
- [ ] Secrets stored in `/etc/clwd/.env` (600 permissions)
- [ ] Systemd security hardening enabled
- [ ] Caddy automatic HTTPS enabled
- [ ] Database not exposed externally
- [ ] Regular backup rotation (7 days)
- [ ] Service runs as non-root user
- [ ] Firewall configured (ports 80, 443, 22)

---

For initial server provisioning and setup instructions, see `infra/README.md`.

For development and architecture documentation, see project README.md and CLAUDE.md.
