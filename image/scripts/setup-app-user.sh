#!/bin/bash
set -euo pipefail

echo "==> Creating app user and directory"

# Create app user with home directory
useradd -m -s /bin/bash app

# Create /app directory
mkdir -p /app

# Set ownership
chown -R app:app /app

# Set permissions (app user has full access, others can read/execute)
chmod 755 /app

# Create a default index.html
cat > /app/index.html <<'EOF'
<!DOCTYPE html>
<html>
<head>
    <title>clwd</title>
</head>
<body>
    <h1>Welcome to clwd</h1>
    <p>Your cloud development environment is ready.</p>
</body>
</html>
EOF

chown app:app /app/index.html
chmod 644 /app/index.html

echo "==> App user and directory setup complete"
