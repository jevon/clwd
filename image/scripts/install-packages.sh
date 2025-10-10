#!/bin/bash
set -euo pipefail

echo "==> Installing required packages"

# Add Caddy repository
apt-get install -y debian-keyring debian-archive-keyring apt-transport-https curl
curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/gpg.key' | gpg --dearmor -o /usr/share/keyrings/caddy-stable-archive-keyring.gpg
curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/debian.deb.txt' | tee /etc/apt/sources.list.d/caddy-stable.list

# Update package lists
apt-get update

# Install all required packages
DEBIAN_FRONTEND=noninteractive apt-get install -y \
  caddy \
  tmux \
  rsync \
  fail2ban \
  ufw \
  curl \
  wget \
  git \
  vim \
  htop \
  net-tools \
  jq

echo "==> Package installation complete"
