#!/bin/bash
set -euo pipefail

echo "==> Configuring services"

# Create Caddy log directory
mkdir -p /var/log/caddy
chown caddy:caddy /var/log/caddy

# Reload systemd daemon
systemctl daemon-reload

# Enable Caddy
systemctl enable caddy

# Enable stub services (they don't do anything yet, but will be there)
systemctl enable claude-code.service
systemctl enable clwdagent.service

echo "==> Services configured"
