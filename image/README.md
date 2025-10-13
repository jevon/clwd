# clwd Golden Image

Packer configuration for building the clwd Ubuntu 24.04 golden image on Hetzner Cloud.

## Prerequisites

- [Packer](https://www.packer.io/) 1.8 or later
- Hetzner Cloud API token

## Building the Image

```bash
# Set your Hetzner Cloud API token
export HCLOUD_TOKEN=your_token_here

# Validate the configuration
packer validate ubuntu-24.04.pkr.hcl

# Build the snapshot
packer build ubuntu-24.04.pkr.hcl
```

## Image Contents

The golden image includes:

### Packages
- **Caddy** - Web server with automatic HTTPS
- **tmux** - Terminal multiplexer
- **rsync** - File synchronization
- **fail2ban** - Intrusion prevention
- **ufw** - Uncomplicated Firewall
- **curl, wget, git, vim, htop, net-tools, jq** - Development tools

### User & Directory
- User `app` with home directory at `/home/app`
- Directory `/app` owned by `app:app` with 755 permissions
- Default index.html in `/app`

### Services
- **caddy.service** - Enabled, serves `/app` on port 80
- **claude-code.service** - Stub service (enabled but does nothing yet)
- **clwdagent.service** - Stub service (enabled but does nothing yet)
- **fail2ban.service** - Enabled for SSH protection

### Security
- UFW firewall enabled with rules:
  - Port 22 (SSH)
  - Port 80 (HTTP)
  - Port 443 (HTTPS)
- SSH password authentication disabled
- SSH key-only authentication required
- fail2ban enabled for SSH brute-force protection

## Customization

### Variables

You can override default variables:

```bash
packer build \
  -var 'snapshot_name=my-custom-snapshot' \
  -var 'server_location=fsn1' \
  -var 'server_type=cx21' \
  ubuntu-24.04.pkr.hcl
```

Available variables:
- `hcloud_token` - Hetzner API token (default: `$HCLOUD_TOKEN`)
- `snapshot_name` - Name for the snapshot (default: `clwd-ubuntu-24.04`)
- `server_location` - Hetzner datacenter (default: `nbg1`)
- `server_type` - Server type for building (default: `cx22`)

## Testing the Image

After building, you can test the snapshot by creating a server from it:

```bash
hcloud server create \
  --image clwd-ubuntu-24.04 \
  --type cpx11 \
  --location nbg1 \
  --name test-clwd \
  --ssh-key your-ssh-key-name
```

Then verify:
```bash
# SSH into the server
ssh root@<server-ip>

# Check services
systemctl status caddy
systemctl status fail2ban

# Check firewall
ufw status

# Check /app directory
ls -la /app
curl http://localhost/
```

## File Structure

```
image/
├── ubuntu-24.04.pkr.hcl       # Main Packer configuration
├── scripts/                    # Provisioning scripts
│   ├── install-packages.sh    # Install required packages
│   ├── setup-app-user.sh      # Create app user and directory
│   ├── configure-services.sh  # Enable and configure services
│   └── configure-security.sh  # Configure firewall and SSH
└── files/                      # Configuration files
    ├── Caddyfile              # Caddy web server config
    ├── claude-code.service    # Claude Code systemd unit
    └── clwdagent.service      # clwd agent systemd unit
```
