# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

clwd is a cloud development environment provisioning system designed to rapidly spin up isolated development environments on Hetzner Cloud. The system provisions pre-built Ubuntu images with Caddy, attaches DNS (*.clwd.run), and serves applications over HTTPS.

**Current Status**: Pre-implementation phase. Repository contains only architectural planning (ROADMAP.md). No code has been written yet.

## Planned Architecture

### High-Level Components

The system will be structured as a monorepo with four main components:

1. **api/** - Control plane API (FastAPI or Go HTTP)
   - Manages project lifecycle (init, list, status, destroy, logs)
   - Handles authentication via Bearer tokens and bootstrap tokens
   - Orchestrates Hetzner Cloud provisioning and DNS
   - Persistence layer (SQLite or Postgres) for users, projects, bootstrap_tokens

2. **cli/** - Go-based command-line client
   - Commands: `init`, `list`, `open`, `logs`, `destroy`
   - Config stored in ~/.config/clwd/config.json
   - Communicates with control plane API

3. **image/** - Packer-based golden image build
   - Creates Hetzner snapshots (clwd-ubuntu-24.04)
   - Pre-installs: Caddy, tmux, rsync, fail2ban, ufw, curl
   - Systemd services: claude-code.service, clwdagent.service
   - Security hardened: UFW rules (22/80/443), SSH key-only auth, fail2ban

4. **infra/** - Infrastructure as code (deployment configs)

### Provisioning Flow

1. User runs `clwd init <project>`
2. CLI calls API POST /v1/projects/init
3. API creates Hetzner instance from golden image snapshot
4. cloud-init injects BOOTSTRAP_TOKEN and BOOTSTRAP_URL
5. clwdbootstrap.sh downloads and executes bootstrap script
6. Agent configures Caddyfile with project domain, installs SSH keys, sets /app permissions
7. DNS A record created for <project>.clwd.run
8. Status transitions: provisioning → bootstrapping → ready
9. Caddy automatically provisions HTTPS via Let's Encrypt

### Key Design Decisions (V1 Scope)

- **Single provider**: Hetzner Cloud only (no multi-cloud abstraction)
- **DNS**: All projects use <project>.clwd.run subdomain
- **Security**: SSH keys only, UFW firewall, fail2ban enabled
- **Credentials**: Claude API keys configured via SSH after init (no encrypted push in V1)
- **No snapshots/backups** of /app directory in V1

### Project States

- `provisioning` - Hetzner instance being created
- `bootstrapping` - cloud-init and bootstrap agent running
- `ready` - DNS propagated, HTTPS working, SSH accessible
- `error` - Provisioning or bootstrap failed
- `deleted` - Instance destroyed

## Development Workflow

### Repository Structure (Planned)

```
api/          - Control plane API server
cli/          - Go CLI client
image/        - Packer configuration for golden image
infra/        - Deployment configurations
.github/      - CI workflows (lint, build, test)
```

### API Endpoints (Planned)

```
POST   /v1/projects/init
GET    /v1/projects
GET    /v1/projects/{id}
GET    /v1/projects/{id}/status
POST   /v1/projects/{id}/destroy
GET    /v1/projects/{id}/logs
GET    /healthz
```

### CLI Commands (Planned)

```bash
clwd init <project> [--region --size --wait --timeout]
clwd list
clwd open <project> [--print]     # SSH into instance or print SSH command
clwd logs <project> [--service --since --follow]
clwd destroy <project> [--force --keep-dns]
```

### Building (Future)

Once code is implemented:
- Go modules for CLI and API
- Packer for image building
- CI runs lint, build, unit tests on PRs
- Dependabot enabled for dependency updates

## Implementation Priority

Follow the milestone order in ROADMAP.md:
1. M0: Repo structure, Go toolchain, CI setup
2. M1: Golden image (Packer)
3. M2: Control plane API MVP
4. M3: Hetzner Cloud adapter
5. M4: cloud-init + bootstrap agent
6. M5: DNS integration
7. M6: CLI commands
8. M7: Readiness gating

## Security Considerations

- API uses Bearer token authentication
- Bootstrap tokens are time-limited (TTL validation)
- SSH password authentication disabled on instances
- UFW rules restrict traffic to ports 22, 80, 443
- fail2ban protects against brute force
- User applications run under non-root `app` user with /app directory ownership
