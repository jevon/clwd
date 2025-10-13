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

# Setup daily backup cron
crontab -u clwd -e
# Add line:
# 0 2 * * * sqlite3 /opt/clwd/clwd.db ".backup /opt/clwd/backups/clwd-$(date +\%Y\%m\%d).db" && find /opt/clwd/backups -name "clwd-*.db" -mtime +7 -delete
```

### Caddy Configuration

Create `/etc/caddy/Caddyfile`:

```
api.clwd.ai {
    reverse_proxy localhost:8080 {
        health_uri /healthz
        health_interval 10s
        health_timeout 5s
    }
}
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
