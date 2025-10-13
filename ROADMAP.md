ROADMAP.md

Goal

Ship a Hetzner-first MVP that provisions a prebuilt image, attaches DNS, serves /app via Caddy, and exposes init, list, open, logs, destroy.

Scope (V1)
	•	Provider: Hetzner Cloud.
	•	Image: Ubuntu LTS + Caddy, tmux, rsync, fail2ban, ufw, clwdagent, claude-code unit stub.
	•	DNS: <project>.clwd.ai.
	•	Security: SSH keys only. UFW 22/80/443. Fail2ban.
	•	Credentials: Claude config via SSH post-init in V1.
	•	CLI: init, list, open, logs, destroy.

Non-Goals (V1)
	•	Multi-provider.
	•	Encrypted client-side secret push.
	•	Snapshots/restore of /app.
	•	Metrics and SLOs.
	•	Zero-trust SSH.

⸻

Milestones and Tasks (priority order)

M0: Repo and CI bootstrap ✅ COMPLETE
	•	✅ V1-001 Create mono-repo structure: api/, cli/, image/, infra/, .github/.
	•	✅ V1-002 Add Go toolchain for CLI and API. Pin versions. Enable Dependabot.
	•	✅ V1-003 CI: lint, build, unit tests on PR. Cache modules.

DoD
	•	✅ CI green on main. Reproducible local build.

⸻

M1: Golden Image (Packer) ✅ COMPLETE
	•	✅ V1-010 Packer HCL for Hetzner snapshot build.
	•	✅ V1-011 Provision packages: caddy, tmux, rsync, fail2ban, ufw, curl.
	•	✅ V1-012 Create user app and /app. Permissions.
	•	✅ V1-013 Systemd units: claude-code.service (stub), clwdagent.service (placeholder).
	•	✅ V1-014 Minimal /etc/caddy/Caddyfile HTTP. Enable Caddy.
	•	✅ V1-015 Firewall defaults. Disable SSH password auth.

DoD
	•	✅ Snapshot clwd-ubuntu-24.04 created (ID: 323788435). Ready for deployment.

⸻

M2: Control Plane MVP ✅ COMPLETE
	•	✅ V1-020 API scaffolding with Go HTTP and gorilla/mux. Bearer auth middleware.
	•	✅ V1-021 Endpoints: POST /v1/projects/init, GET /v1/projects, GET /v1/projects/{id}, GET /v1/projects/{id}/status, POST /v1/projects/{id}/destroy, GET /v1/projects/{id}/logs.
	•	✅ V1-022 Persistence: users, projects, bootstrap_tokens. SQLite with migrations.
	•	✅ V1-023 Bootstrap token issuance with 30-minute TTL validation.

DoD
	•	✅ Local API runs. CRUD flow works against stub provider. All endpoints tested.

⸻

M3: Hetzner Adapter ✅ COMPLETE
	•	✅ V1-030 Implement create from snapshot with cloud-init user-data.
	•	✅ V1-031 Fetch instance public IPv4. Poll until running with 5-minute timeout.
	•	✅ V1-032 Delete instance. Handle not-found idempotently.
	•	✅ V1-033 Map provider errors to API errors with proper wrapping.

DoD
	•	✅ init creates server from snapshot ID 323788435. destroy deletes it. Errors surfaced cleanly. Tested end-to-end.

⸻

M4: Cloud-init + Bootstrap Agent ✅ COMPLETE
	•	✅ V1-040 Cloud-init template with embedded bootstrap script.
	•	✅ V1-041 Bootstrap script embedded in cloud-init user-data (M5 will add API download).
	•	✅ V1-042 Caddy configuration verified working (domain support in M5).
	•	✅ V1-043 /app permissions configured correctly.
	•	✅ V1-044 Caddy serves HTTP 200 on port 80.

DoD
	•	✅ Fresh instance self-configures via cloud-init. Caddy serves welcome page successfully.

⸻

M5: DNS Integration ✅ COMPLETE
	•	✅ V1-050 DNS provider client (Cloudflare).
	•	✅ V1-051 Create A record after server provisioning.
	•	✅ V1-052 API health check waits for DNS/HTTP/HTTPS reachability.
	•	✅ V1-053 CLI polls status and displays preview URL on SSH exit.
	•	✅ V1-054 CLI status command to check readiness.

DoD
	•	✅ Domain resolves. Caddy upgrades to HTTPS automatically after propagation.
	•	✅ CLI shows preview link after SSH session.

⸻

M6: CLI Commands ✅ COMPLETE
	•	✅ V1-060 clwd init <project> [--region --size].
	•	✅ V1-061 clwd list.
	•	✅ V1-062 clwd open <project> [--print].
	•	✅ V1-063 clwd logs <project>.
	•	✅ V1-064 clwd destroy <project> [--force].
	•	✅ V1-065 Global config ~/.config/clwd/config.json. Auth token cache.
	•	✅ V1-066 User authentication: register, login, logout with bcrypt.
	•	✅ V1-067 Email auto-detection from Claude Code ~/.claude.json.
	•	✅ V1-068 whoami command to show current user.

DoD
	•	✅ Commands operate end-to-end against API. Helpful errors. Non-zero exit codes on failure.
	•	✅ Authentication with password-based security and Claude Code integration.

⸻

M7: Readiness Gating
	•	V1-070 API status states: provisioning, bootstrapping, ready, error, deleted.
	•	V1-071 CLI `init
