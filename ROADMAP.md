ROADMAP.md

Goal

Ship a Hetzner-first MVP that provisions a prebuilt image, attaches DNS, serves /app via Caddy, and exposes init, list, open, logs, destroy.

Scope (V1)
	•	Provider: Hetzner Cloud.
	•	Image: Ubuntu LTS + Caddy, tmux, rsync, fail2ban, ufw, clwdagent, claude-code unit stub.
	•	DNS: <project>.clwd.run.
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
	•	⏳ Snapshot clwd-ubuntu-24.04 created. Boots. Caddy serves /app on port 80.
	   (Configuration complete, requires Packer + HCLOUD_TOKEN to build and test)

⸻

M2: Control Plane MVP
	•	V1-020 API scaffolding with FastAPI or Go HTTP. Bearer auth.
	•	V1-021 Endpoints: POST /v1/projects/init, GET /v1/projects, GET /v1/projects/{id}, GET /v1/projects/{id}/status, POST /v1/projects/{id}/destroy, GET /v1/projects/{id}/logs.
	•	V1-022 Persistence: users, projects, bootstrap_tokens. SQLite or Postgres.
	•	V1-023 Bootstrap token issuance and TTL validation.

DoD
	•	Local API runs. CRUD flow works against stub provider.

⸻

M3: Hetzner Adapter
	•	V1-030 Implement create from snapshot with cloud-init user-data.
	•	V1-031 Fetch instance public IPv4. Poll until running.
	•	V1-032 Delete instance. Handle not-found idempotently.
	•	V1-033 Map provider errors to API errors.

DoD
	•	init creates server. destroy deletes it. Errors surfaced cleanly.

⸻

M4: Cloud-init + Bootstrap Agent
	•	V1-040 Cloud-init template renders BOOTSTRAP_TOKEN and BOOTSTRAP_URL.
	•	V1-041 clwdbootstrap.sh downloads bootstrap script from API and executes.
	•	V1-042 Agent writes final Caddyfile with domain. Reloads Caddy.
	•	V1-043 Agent installs user SSH authorized_keys. Ensures /app perms.
	•	V1-044 Health endpoint /healthz responds 200.

DoD
	•	Fresh instance self-configures. Health OK.

⸻

M5: DNS Integration
	•	V1-050 DNS provider client (Cloudflare or Hetzner DNS).
	•	V1-051 Create A record before bootstrap.
	•	V1-052 API health check waits for HTTP-01 reachability then marks ready.

DoD
	•	Domain resolves. Caddy upgrades to HTTPS automatically after propagation.

⸻

M6: CLI Commands
	•	V1-060 clwd init <project> [--region --size --wait --timeout].
	•	V1-061 clwd list.
	•	V1-062 clwd open <project> [--print].
	•	V1-063 clwd logs <project> [--service --since --follow].
	•	V1-064 clwd destroy <project> [--force --keep-dns].
	•	V1-065 Global config ~/.config/clwd/config.json. Auth token cache.

DoD
	•	Commands operate end-to-end against API. Helpful errors. Non-zero exit codes on failure.

⸻

M7: Readiness Gating
	•	V1-070 API status states: provisioning, bootstrapping, ready, error, deleted.
	•	V1-071 CLI `init
