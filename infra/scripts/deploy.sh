#!/bin/bash
set -e

# Deploy script for clwd API
# Usage: ./deploy.sh <binary-path> <server-host>

BINARY_PATH=$1
SERVER_HOST=$2
REMOTE_USER=clwd
REMOTE_PATH=/opt/clwd

if [ -z "$BINARY_PATH" ] || [ -z "$SERVER_HOST" ]; then
    echo "Usage: $0 <binary-path> <server-host>"
    exit 1
fi

echo "→ Deploying clwd-api to $SERVER_HOST..."

# Backup current binary
echo "→ Creating backup of current binary..."
ssh ${REMOTE_USER}@${SERVER_HOST} "
    if [ -f ${REMOTE_PATH}/clwd-api ]; then
        cp ${REMOTE_PATH}/clwd-api ${REMOTE_PATH}/clwd-api.backup
    fi
"

# Stop service
echo "→ Stopping service..."
ssh ${REMOTE_USER}@${SERVER_HOST} "sudo systemctl stop clwd-api"

# Upload new binary
echo "→ Uploading new binary..."
scp ${BINARY_PATH} ${REMOTE_USER}@${SERVER_HOST}:${REMOTE_PATH}/clwd-api

# Set permissions
echo "→ Setting permissions..."
ssh ${REMOTE_USER}@${SERVER_HOST} "chmod +x ${REMOTE_PATH}/clwd-api"

# Start service
echo "→ Starting service..."
ssh ${REMOTE_USER}@${SERVER_HOST} "sudo systemctl start clwd-api"

# Wait for service to be ready
echo "→ Waiting for service to be ready..."
sleep 3

# Health check
echo "→ Running health check..."
for i in {1..10}; do
    if curl -sf https://api.clwd.ai/healthz > /dev/null 2>&1; then
        echo "✓ Service is healthy!"
        echo "✓ Deployment successful!"
        exit 0
    fi
    echo "  Waiting for health check... ($i/10)"
    sleep 3
done

# Health check failed - rollback
echo "✗ Health check failed. Rolling back..."
ssh ${REMOTE_USER}@${SERVER_HOST} "
    sudo systemctl stop clwd-api
    if [ -f ${REMOTE_PATH}/clwd-api.backup ]; then
        mv ${REMOTE_PATH}/clwd-api.backup ${REMOTE_PATH}/clwd-api
    fi
    sudo systemctl start clwd-api
"

echo "✗ Deployment failed and rolled back."
exit 1
