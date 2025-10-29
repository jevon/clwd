# clwd

[![Deploy API](https://github.com/jevon/clwd/actions/workflows/deploy-api.yml/badge.svg)](https://github.com/jevon/clwd/actions/workflows/deploy-api.yml)

Provision isolated cloud development environments on Hetzner Cloud. Each instance boots from a pre-built golden image (Ubuntu 24.04, Caddy, hardened systemd units), attaches to DNS (*.clwd.run), and serves over HTTPS via Let's Encrypt.

Early implementation phase. See ROADMAP.md for milestones.

## Components

- **api/** - Control plane (Go HTTP server, SQLite persistence, Hetzner API orchestration)
- **cli/** - Client (Go binary, communicates via REST to control plane)
- **image/** - Packer build for golden image snapshots
- **infra/** - Deployment configurations

## Provisioning Flow

```
CLI: clwd init <project>
  → API: POST /v1/projects/init
  → Hetzner: create instance from snapshot
  → cloud-init: inject bootstrap token + URL
  → clwdbootstrap.sh: configure Caddy, SSH keys, /app permissions
  → DNS: A record for <project>.clwd.run
  → Status: provisioning → bootstrapping → ready
```

## Build

Requires Go 1.24+, Packer for image builds.

```bash
cd cli && go build -o clwd
cd api && go build -o clwd-api
```

## Golden Image

```bash
cd image
packer build -var 'hetzner_token=...' ubuntu-24.04.pkr.hcl
```

Installs: Caddy, tmux, rsync, fail2ban, ufw
Systemd services: claude-code.service, clwdagent.service
Security: UFW (22/80/443), SSH key-only auth, fail2ban enabled

## API Endpoints

```
POST   /v1/projects/init         # Provision instance
GET    /v1/projects              # List projects
GET    /v1/projects/{id}/status  # Check status
POST   /v1/projects/{id}/destroy # Terminate instance
GET    /v1/projects/{id}/logs    # Bootstrap logs
GET    /healthz                  # Health check
```

## CLI Usage

```bash
clwd init <project>           # Provision new environment
clwd list                     # Show all projects
clwd open <project>           # SSH into instance
clwd logs <project> --follow  # Stream bootstrap logs
clwd destroy <project>        # Terminate and cleanup
```

## Security

- Bearer token authentication for API
- Time-limited bootstrap tokens (validated by TTL)
- SSH key-only access (password auth disabled)
- UFW firewall (ports 22/80/443 only)
- fail2ban for brute-force protection
- Non-root `app` user owns /app directory

## License

TBD
