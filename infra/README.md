# clwd Infrastructure

## Server Setup

### Initial Server Provisioning

1. Create Hetzner cx22 server (Ubuntu 24.04)
2. Point api.clwd.ai DNS to server IP
3. SSH into server as root

### One-Time Setup Script

Run as root:

```bash
# Create clwd user
useradd -r -s /bin/bash -d /opt/clwd -m clwd

# Create directory structure
mkdir -p /opt/clwd/backups /etc/clwd
chown -R clwd:clwd /opt/clwd
chown clwd:clwd /etc/clwd
chmod 700 /etc/clwd

# Install dependencies
apt update
apt install -y caddy sqlite3

# Copy systemd service
# (Upload infra/systemd/clwd-api.service to server first)
cp clwd-api.service /etc/systemd/system/
systemctl daemon-reload
systemctl enable clwd-api

# Create .env file
cat > /etc/clwd/.env <<'EOF'
HETZNER_TOKEN=your_token_here
CLOUDFLARE_API_TOKEN=your_token_here
CLOUDFLARE_ZONE_ID=your_zone_id_here
CLWD_DOMAIN=clwd.ai
DB_PATH=/opt/clwd/clwd.db
LISTEN_ADDR=:8080
EOF
chmod 600 /etc/clwd/.env

# Setup daily backup cron (programmatically)
echo '0 2 * * * sqlite3 /opt/clwd/clwd.db ".backup /opt/clwd/backups/clwd-$(date +\%Y\%m\%d).db" && find /opt/clwd/backups -name "clwd-*.db" -mtime +7 -delete' | crontab -u clwd -

# Initialize database (creates schema on first run)
sudo -u clwd /opt/clwd/clwd-api &
sleep 2
pkill clwd-api
```

### Caddy Configuration

Copy Caddyfile to server:
```bash
# On your local machine
scp infra/caddy/Caddyfile root@api.clwd.ai:/etc/caddy/Caddyfile
```

Restart Caddy:
```bash
systemctl restart caddy
```

### SSH Deploy Key

Generate deploy key for GitHub Actions:

```bash
# On your local machine
ssh-keygen -t ed25519 -C "github-actions-deploy" -f clwd-deploy-key

# Copy public key to server
ssh-copy-id -i clwd-deploy-key.pub clwd@api.clwd.ai

# Add private key to GitHub Secrets as DEPLOY_SSH_KEY
# (Repository Settings → Secrets and variables → Actions → New repository secret)
```

## Verify Setup

After completing the setup, verify each component is working correctly:

### 1. Check User and Permissions
```bash
# Verify clwd user exists
id clwd

# Check directory ownership
ls -la /opt/clwd
ls -la /etc/clwd

# Should show: drwx------ 2 clwd clwd ... /etc/clwd
```

### 2. Check Database
```bash
# Verify database file exists and has correct schema
sudo -u clwd sqlite3 /opt/clwd/clwd.db ".tables"
# Should show: bootstrap_tokens  projects  users

# Check schema details
sudo -u clwd sqlite3 /opt/clwd/clwd.db ".schema users"
```

### 3. Check Service
```bash
# Verify service is enabled and running
systemctl status clwd-api

# Check service logs
journalctl -u clwd-api -n 50

# Test API endpoint
curl http://localhost:8080/healthz
# Should return: {"status":"ok"}
```

### 4. Check Caddy
```bash
# Verify Caddy is running
systemctl status caddy

# Check Caddy config
caddy validate --config /etc/caddy/Caddyfile

# Test reverse proxy
curl -I https://api.clwd.ai/healthz
# Should return: 200 OK
```

### 5. Check Cron Job
```bash
# Verify backup cron job is installed
crontab -u clwd -l

# Test backup manually
sudo -u clwd sqlite3 /opt/clwd/clwd.db ".backup /opt/clwd/backups/test-backup.db"
ls -lh /opt/clwd/backups/
```

### 6. Check DNS
```bash
# Verify DNS resolution
dig api.clwd.ai +short
# Should return: your.server.ip

# Test from external location
curl -I https://api.clwd.ai/healthz
```

### Troubleshooting

If any checks fail:

- **Service won't start**: Check logs with `journalctl -u clwd-api -n 100`
- **Permission denied**: Verify ownership with `ls -la` and fix with `chown`
- **Database errors**: Ensure `/opt/clwd` is writable by clwd user
- **Caddy errors**: Validate config with `caddy validate --config /etc/caddy/Caddyfile`
- **DNS not resolving**: Wait 5-10 minutes for propagation, or check DNS provider settings
