# DockLog 🐳

<p align="center">
  <img src="frontend/public/logo-horizontal.png?v=2" alt="DockLog Logo" height="80">
</p>

<p align="center">
  <strong>High-performance, real-time Docker log viewer built for teams.</strong>
</p>

<p align="center">
  <a href="https://www.docklog.dev">Official Website</a> |
  <a href="https://www.docklog.dev/docs">Online Documentation</a>
</p>

<p align="center">
  Lightweight. Secure. Modern. Built for real-world Docker environments.
</p>

<p align="center">
  DockLog provides real-time log streaming, RBAC, audit logging, system monitoring, Docker container management, and optional Kubernetes visibility in a clean modern interface.
</p>

<p align="center">
  <img src="https://img.shields.io/docker/pulls/aimldev/docklog" alt="Docker Pulls">
  <img src="https://img.shields.io/github/license/dockloghq/docklog" alt="License">
  <img src="https://img.shields.io/badge/version-1.2.0-0891b2" alt="Version">
  <img src="https://img.shields.io/badge/Backend-Go-00add8" alt="Backend">
  <img src="https://img.shields.io/badge/Frontend-Vue--3-42b883" alt="Frontend">
  <img src="https://img.shields.io/github/stars/dockloghq/docklog?style=social" alt="GitHub Stars">
</p>

---

> ⚡ Average setup time: under 2 minutes.

DockLog focuses on fast deployment, low resource usage, and team-safe Docker visibility without requiring heavyweight observability tooling.

---

# 📸 Preview

## 📊 Dashboard

<p align="center">
  <img src="assets/dashboard.webp" alt="Dashboard" style="max-height: 400px; height: auto; width: auto;">
</p>

Real-time Docker monitoring with lightweight system metrics and container controls.

---

## 🐳 Container Management

<p align="center">
  <img src="assets/containers.webp" alt="Containers" style="max-height: 400px; height: auto; width: auto;">
</p>

Monitor, control, and manage containers with fast operational actions.

---

## 📜 Real-Time Logs

<p align="center">
  <img src="assets/logs.webp" alt="Logs" style="max-height: 400px; height: auto; width: auto;">
</p>

Stream container logs live with search, highlighting, and multi-container layout.

---

## 📈 System Health

<p align="center">
  <img src="assets/health.webp" alt="System Health" style="max-height: 400px; height: auto; width: auto;">
</p>

Historical CPU and memory charts with configurable time ranges.

---

## 🔐 RBAC & Staff Management

<p align="center">
  <img src="assets/rbac.webp" alt="RBAC" style="max-height: 400px; height: auto; width: auto;">
</p>

Granular container-level permissions with wildcard and regex-based access control.

---

## 🕵️ Security Audit Logs

<p align="center">
  <img src="assets/audit-logs.webp" alt="Audit Logs" style="max-height: 400px; height: auto; width: auto;">
</p>

Track administrative actions and security events with a complete audit trail.

---

## 🔔 Notifications

<p align="center">
  <img src="assets/notification.webp" alt="Notifications" style="max-height: 400px; height: auto; width: auto;">
</p>

Route events to email, Telegram, ntfy, Slack, Microsoft Teams, Discord, or a custom HTTPS webhook with per-channel filters.

---

## 🚨 Alert Rules

<p align="center">
  <img src="assets/alerts.webp" alt="Alert Rules" style="max-height: 400px; height: auto; width: auto;">
</p>

Monitor containers with configurable rules for CPU, memory, restarts, and offline detection.

---

## ➕ Create Alert

<p align="center">
  <img src="assets/new-alert.webp" alt="Create Alert" style="max-height: 400px; height: auto; width: auto;">
</p>

Define thresholds, severity, cooldowns, and notification channels for each alert rule.

---

# 🚀 Why DockLog?

Most Docker log viewers are built for a single administrator. DockLog is built for the entire team.

- **Team-First Security**: Wildcard and regex-based RBAC so developers only see the containers they need.
- **Audit Everything**: Full trail of who started, stopped, or changed containers.
- **Zero-Config Deployment**: No external database. Single container, embedded Vue UI, SQLite on disk.
- **Performance Without Compromise**: Go backend with a small memory footprint.
- **Modern UI**: Responsive dashboard with system/light/dark theme support.

---

# ✨ Features

## 📜 Real-Time Log Streaming

- **Search several containers** (`Logs → Search several containers`): Find a text or a level in the logs of all or chosen containers, on all hosts, sorted by time.
- **Readable JSON logs**: JSON lines show their level, message and fields; click the arrow to see the whole object.
- WebSocket live streaming with JWT subprotocol auth (no tokens in URLs)
- Infinite scroll and manual history loading
- Log search, highlighting, and safe HTML rendering
- Auto-scroll with reconnect handling
- RFC3339Nano timestamp filtering

## 🔐 Advanced RBAC

- Wildcard permissions (`backend-*`) and full regex (`^prod-.*$`)
- Per-user start / stop / restart / delete rights
- Staff management and container-level isolation

## 🕵️ Audit & Security

- JWT authentication with session invalidation on password change
- First-login forced password reset
- Login rate limiting
- Client access control for the web UI (origin validation)
- Native API clients supported via standard JWT (no shared secrets in this repo)
- Full audit trail for sensitive actions

See [Security & RBAC](docs/SECURITY.md) for details.

## 🐝 Docker Swarm (built-in)

When connected to a Docker Engine in Swarm mode:

- Dedicated **Swarm** view with services, nodes, and cluster tasks
- View and scale service replica counts with RBAC checks
- Inspect Swarm manager and worker nodes with availability controls (`active`, `pause`, `drain`)
- Track desired vs. current execution states and failure messages for tasks across nodes
- Stream live logs aggregated across Swarm service replicas

## 🧹 Docker Storage, Live Processes & Updates

- **Docker Storage & Prune** (`Settings → Docker Storage`): Inspect `docker system df` (Images, Containers, Volumes, Build Cache), run **Safe Cleanup (No Volumes)**, **Images Only**, **Volumes Only**, **Unused Networks**, or **Prune All Unused**, and delete individual images, volumes, or networks in the Resource Explorer.
- **Dynamic Container Columns & Live I/O**: Customize visible columns (`CPU`, `Memory`, `Uptime`, `Network`, `Disk I/O`, `Ports`, `Created`, `Status`) with real-time WebSocket stats, limits, and 1-minute averages.
- **Live Processes (`docker top`), Pull & Recreate**: Inspect running container processes, check registry digests, pull newer images, and recreate containers directly from Container Details.
- **Update overview** (`Containers → Updates`): One list of every container with a newer image, on all hosts, with an Update button. Checked once a day; turn on "Version updates" for a notification channel to be told.
- **Private registries** (`Settings → Registries`): Save a sign-in per registry, such as GitHub, GitLab, Docker Hub or your own. Pulls, update checks and Compose stacks use it. Each host has its own. If DockLog runs outside Docker, Compose uses the `docker login` of that computer instead.
- **Two-factor sign-in** (`Settings → Security & Auth`): Each user can require a code from an authenticator app, with ten recovery codes for emergencies. **Sign out everywhere** ends all other sessions.
- **API tokens & Prometheus** (`Settings → Security & Auth`): Tokens for scripts and monitoring, read only unless you choose otherwise. Prometheus reads `/metrics`. See [Prometheus](#prometheus).
- **Backup & restore** (`Settings → Backup`): Download users, rules, channels, hosts, registries, settings and history in one encrypted file, and restore it here or on a new server. Saved logs, containers and volumes are not part of it.
- **In-App Self-Update** (`Settings → About DockLog`): Update DockLog to the latest image with automatic container rollback on failure.

## ☸️ Kubernetes (optional)

When `RUNTIME_MODE` is `kubernetes` or `both`:

- Namespace-scoped pod list, detail views, live logs, and shell access
- Workload hub for deployments, HPAs, services, and cluster events
- Namespace allowlist via `K8S_NAMESPACES`
- Graceful startup when the cluster is unreachable (UI shows connection status)

## 🎨 Modern UI

- Ocean/cyan design system with theme-aware logos
- **Auto / Light / Dark** theme (follows system by default)
- Mobile-friendly layout with responsive sidebar and search
- Lazy-loaded routes for faster initial load

## 📊 System Monitoring

- Host CPU and memory with live WebSocket stats
- Per-container metrics and historical charts
- Health dashboard with usage trends

## ⚡ High Performance

- ~30–50 MB RAM typical
- 10k+ log lines/sec throughput
- Embedded frontend in a single Go binary
- Optimized log rendering (capped DOM buffer)

---

# ⚙️ Configuration

## Several hosts

One DockLog can show the containers, logs, stats and shells of other Docker hosts. Each other host runs its own DockLog as an agent, and the main one talks to it. You sign in only at the main DockLog.

The easy way: as an administrator, open **Settings → Hosts → Add host** on the main DockLog. It makes a secret, gives you the command or Compose file for the other server, tests the connection and saves the host. Nothing has to be restarted. Hosts can be edited and removed there too.

The rest of this section sets up the same thing with environment variables. Hosts from `DOCKLOG_HOSTS` keep working next to the ones added in the settings, and can be changed only in `DOCKLOG_HOSTS`.

On every other host, use the same secret of at least 32 characters (`openssl rand -hex 32`):

```yaml
services:
  docklog:
    image: aimldev/docklog:latest-agent
    command: ["docklog", "agent-only"]
    environment:
      - DOCKLOG_AGENT_SECRET=<secret>
      - SECRET_KEY=<another random value>
      - ALLOW_RESTART=true # what may be done on this host
    ports:
      - "8000:8000"
    volumes:
      - /var/run/docker.sock:/var/run/docker.sock
      - /proc:/host/proc:ro
      - ./data:/app/data
```

On the main DockLog:

| Variable                      | Description                                                                             | Default   |
| ----------------------------- | --------------------------------------------------------------------------------------- | --------- |
| `DOCKLOG_HOSTS`               | The other hosts, such as `nas=http://10.0.0.5:8000,vps=https://docklog.example.com`      | _(empty)_ |
| `DOCKLOG_HOSTS_SECRET`        | The secret of the other hosts                                                           | _(empty)_ |
| `DOCKLOG_HOSTS_SECRET_<NAME>` | A separate secret for one host. In the name, use capitals, and `_` for `-` and `.`       | _(empty)_ |
| `DOCKLOG_HOST_NAME`           | What to call this host, in the host list of the main DockLog and in alerts               | `local`, in alerts the name Docker reports |

- Secrets saved in the settings are encrypted with `SECRET_KEY`. If you change that key, enter them again.
- Pick a host in the header, or turn on **All hosts** in the container list to see everything at once.
- The tags that end in `-agent` are about half the download, because they come without Docker Compose. To open Compose files on a host, use the normal tag there.
- A user's permissions and container patterns count on every host. An action also needs its `ALLOW_*` setting on the host where it happens.
- Alert rules, notifications and the audit log belong to each host. To use one set of rules everywhere, switch on **On all hosts** in a rule of the main DockLog: every other host applies it too, and the alerts go to the channels of the main DockLog. The other hosts need DockLog 1.3.0 or newer. The main DockLog asks them every 15 seconds.
- Whoever has the secret has full access to the agent. Use HTTPS, a VPN or a private network between the hosts, and give each host its own secret if you do not trust them equally.


## Prometheus

`/metrics` gives the CPU, memory and disk use of every host, and the state, health, CPU and memory of every container. Create a read-only API token under **Settings → Security & Auth**. The answer holds only the containers that the owner of the token may see.

```yaml
scrape_configs:
  - job_name: docklog
    scrape_interval: 30s
    scrape_timeout: 10s
    authorization:
      credentials: docklog_...
    static_configs:
      - targets: ["docklog.example.com:8000"]
```

Ask only the main DockLog. Its answer includes the other hosts, with the label `host`. The same token works for the API: `curl -H "Authorization: Bearer docklog_..." https://docklog.example.com/api/containers`.

## Single sign-on

DockLog can sign users in through any OpenID Connect provider, such as Authentik, Keycloak, Authelia, Google, Entra ID or Okta. The password form keeps working next to it.

1. Create a confidential web client at your provider with the redirect address `https://<your DockLog address>/api/auth/oidc/callback`.
2. Set these variables and restart DockLog:

| Variable                | Description                                                                                   | Default                 |
| ----------------------- | --------------------------------------------------------------------------------------------- | ----------------------- |
| `OIDC_ISSUER_URL`       | Address of the provider. It must serve `/.well-known/openid-configuration`                     | _(empty, off)_          |
| `OIDC_CLIENT_ID`        | Client ID from the provider                                                                   | _(empty, off)_          |
| `OIDC_CLIENT_SECRET`    | Client secret from the provider                                                               | _(empty)_               |
| `OIDC_REDIRECT_URL`     | The redirect address, in full. Set it when DockLog runs behind an HTTPS proxy                  | from the request        |
| `OIDC_AUTO_CREATE`      | Create an account on first sign-in. It sees no container until an administrator allows some   | `false`                 |
| `OIDC_LINK_BY_USERNAME` | Link the first sign-in to the existing DockLog account with the same username                 | `false`                 |
| `OIDC_ALLOWED_GROUPS`   | Only members of these groups may sign in (comma-separated)                                    | everyone                |
| `OIDC_ADMIN_GROUP`      | Members are administrators. Checked at every sign-in, for accounts created by single sign-on   | _(empty)_               |
| `OIDC_USERNAME_CLAIM`   | Claim that holds the username                                                                 | `preferred_username`    |
| `OIDC_GROUPS_CLAIM`     | Claim that holds the groups                                                                   | `groups`                |
| `OIDC_SCOPES`           | Scopes to ask for, separated by spaces                                                        | `openid profile email`  |
| `OIDC_BUTTON_LABEL`     | Text of the sign-in button                                                                    | `Sign in with SSO`      |

With both `OIDC_AUTO_CREATE` and `OIDC_LINK_BY_USERNAME` off, nobody new can sign in, so turn on at least one. Use `OIDC_LINK_BY_USERNAME` only if people cannot choose their own username at the provider: whoever is called `admin` there gets the DockLog `admin` account.

Google sends no username, so set `OIDC_USERNAME_CLAIM=email`. With a public provider such as Google, keep `OIDC_AUTO_CREATE` off or anyone with an account there can sign in.

## Environment Variables

| Variable             | Description                                                                                             | Default                       |
| -------------------- | ------------------------------------------------------------------------------------------------------- | ----------------------------- |
| `SECRET_KEY`         | JWT signing secret. **Required in production.** If empty, a key is generated next to the database.      | *(generated)*                 |
| `ADMIN_PASSWORD`     | Password for the first `admin` account. Used only when no admin exists yet.                             | *(random, printed in the log)* |
| `DB_PATH`            | SQLite database path                                                                                    | `/app/data/docklog.db` in the image |
| `STATS_RETENTION_DAYS` | Days to keep CPU and memory history                                                                     | `7`                           |
| `AUDIT_RETENTION_DAYS` | Days to keep the audit log and the alert history                                                        | `90`                          |
| `LOG_ARCHIVE`        | Save container logs, so that they stay readable after a container is recreated or removed (Docker only) | `false`                       |
| `LOG_ARCHIVE_DAYS`   | Days to keep the log of a removed container                                                             | `14`                          |
| `LOG_ARCHIVE_MAX_MB` | Disk space for saved logs. The oldest lines are deleted first                                           | `1024`                        |
| `OIDC_ISSUER_URL`, `OIDC_CLIENT_ID` | Turn on single sign-on. See [Single sign-on](#single-sign-on)                              | _(empty)_                     |
| `DOCKLOG_HOSTS`, `DOCKLOG_AGENT_SECRET` | Show other Docker hosts. See [Several hosts](#several-hosts)                        | _(empty)_                     |
| `PORT`               | HTTP listen port                                                                                        | `8000`                        |
| `DOCKER_HOST`        | Docker daemon socket                                                                                    | `unix:///var/run/docker.sock` |
| `RUNTIME_MODE`       | Runtime backend mode (`docker`, `kubernetes`, `both`). Controls which APIs and UI sections are enabled. | `docker`                      |
| `K8S_NAMESPACES`              | Comma-separated namespace allowlist. Empty = all namespaces allowed by cluster RBAC.                    | _(empty)_                     |
| `K8S_CONTEXT`                 | Kubernetes context override                                                                             | _(empty)_                     |
| `KUBECONFIG`                  | Path to kubeconfig                                                                                      | _(empty)_                     |
| `K8S_API_SERVER`              | Override Kubernetes API server URL from kubeconfig                                                      | _(empty)_                     |
| `K8S_REWRITE_LOCALHOST`       | Rewrite `127.0.0.1` / `localhost` in kubeconfig to `host.docker.internal` when running in Docker        | auto (`true` in Docker)       |
| `K8S_INSECURE_SKIP_TLS_VERIFY`| Skip TLS verification for the Kubernetes API (local/dev only)                                         | `false`                       |
| `DISABLE_AUTH`                | Disable auth (in-memory DB, no login). `NO_AUTH=true` is an alias.                                      | `false`                       |
| `CLIENT_ACCESS`      | Restrict `/api` and `/ws` to web UI + native clients (`strict` or `off`)                                | `strict`                      |
| `ALLOWED_ORIGINS`    | Extra browser origins for the Vue UI (comma-separated URLs)                                             | _(empty)_                     |
| `TRUST_PROXY`        | Honor `X-Forwarded-`\* headers when behind a reverse proxy                                              | `false`                       |
| `DEBUG_MODE`         | Enable verbose internal debug logs in container output                                                  | `false`                       |
| `ENV`                | Set to `production` to disable localhost origin bypass                                                  | _(empty)_                     |
| `ALLOW_START`        | Allow start action (no-auth mode env flags)                                                             | `false`                       |
| `ALLOW_STOP`         | Allow stop action                                                                                       | `false`                       |
| `ALLOW_RESTART`      | Allow restart action                                                                                    | `false`                       |
| `ALLOW_DELETE`       | Allow delete action                                                                                     | `false`                       |
| `ALLOW_SHELL`        | Allow interactive shell over WebSocket (`ALLOW_BASH` is an alias)                                       | `false`                       |
| `ALLOW_COMPOSE`      | Let administrators open, edit and deploy Compose files. This is full access to the server               | `false`                       |
| `COMPOSE_STACKS_DIR` | Where the files of stacks made in DockLog are kept. Must be in a volume                                  | `compose_stacks` next to the database |
| `EXCLUDE_CONTAINERS` | Comma-separated container names to hide from the dashboard                                              | _(empty)_                     |
| `UPDATE_CHECK_INTERVAL`       | How often to look for newer images of all containers, such as `12h`; `off` to never do it by itself | `24h` |
| `HOST_PROC`          | Host `/proc` mount path for real host CPU/RAM stats inside Docker (e.g. `/host/proc`)                   | auto (`/host/proc` if mounted) |

The DockLog container itself is **always hidden** (matched by name `docklog` or image containing `docklog`).

### Notifications

Configure notifications from **Admin → Notifications** in the UI. The settings are stored in SQLite, with SMTP passwords, bot tokens and ntfy tokens encrypted; there are no environment variables for notification delivery.

- **Master switch** turns delivery on or off for all channels.
- **Per channel** (Email, Telegram, ntfy, Slack, Microsoft Teams, Discord, **Custom webhook**): enable/disable, and event filters.
- **Custom webhook** — POST JSON to any HTTPS endpoint (PagerDuty, n8n, Zapier, your own service). Set a display name and webhook URL in the UI.
- **Event types** (chosen per channel): container actions (start/stop/restart/delete), security events (blocked or failed actions), admin actions (password reset, log export), intelligent alerts, and newer versions of DockLog and of your images.
- **Email** uses your SMTP server: TLS on port 465, STARTTLS elsewhere. **Telegram** needs a bot from @BotFather and a chat ID. **ntfy** works with ntfy.sh and your own server.

**Custom webhook JSON payloads** (`Content-Type: application/json`):

- **Audit / admin events** — `type: "audit"` with `title`, `user`, `action`, `resource`, `status`, `message`, `timestamp`, `source`
- **Alert rules** — `type: "alert"` with `title`, `ruleId`, `severity`, `container`, `host`, `source`, `message`, `recovery`, `timestamp`

Legacy env-based webhook URLs are migrated into `notification_channels` on first startup if present.

### Kubernetes (Docker Compose)

When `RUNTIME_MODE` is `kubernetes` or `both`, DockLog needs API access to a cluster. Without a kubeconfig, DockLog **starts anyway** and shows a warning; the Pods page reports the connection error.

**Option A — mount your local kubeconfig.** With this repository, add the Kubernetes file:

```bash
docker compose -f docker-compose.yaml -f docker-compose.k8s.yaml up -d
```

Or add the same settings to your own compose file:

```yaml
environment:
  - RUNTIME_MODE=both
  - KUBECONFIG=/app/kube/config
  - K8S_NAMESPACES=default,prod
volumes:
  - ${HOME}/.kube:/app/kube:ro
```

**Option B — run DockLog inside the cluster** with a ServiceAccount that can list pods/namespaces (in-cluster config is detected automatically).

**Docker Desktop / local clusters:** kubeconfig often points at `https://127.0.0.1:PORT`. Inside a container that address is unreachable, so DockLog rewrites it to `host.docker.internal` and sets TLS `ServerName=localhost` to match the Docker Desktop certificate. If you still see TLS errors after `docker compose up -d --build`, set `K8S_INSECURE_SKIP_TLS_VERIFY=true` in your environment.

### Production checklist

1. Generate and set a strong `SECRET_KEY`:

```bash
openssl rand -base64 32
```

2. Set `ENV=production` (or `GO_ENV=production`).
3. Keep `CLIENT_ACCESS=strict`.
4. Run behind Nginx, Traefik, or Caddy with HTTPS and set `TRUST_PROXY=true`.
5. Sign in as `admin` with the password from the first start log, and choose a new one.
6. Restrict network access to trusted users only (Docker socket access is high privilege).

### Client access

| Client                  | How it connects                                                           |
| ----------------------- | ------------------------------------------------------------------------- |
| **Vue web UI**          | Served by DockLog; sends `X-DockLog-Client: web` and passes origin checks |
| **Native mobile app**   | Standard JWT after `POST /api/token`; no extra headers published here     |
| **curl / random sites** | Blocked when `CLIENT_ACCESS=strict`                                       |

Set `CLIENT_ACCESS=off` only for local debugging.

### DockLog Mobile (companion app)

The official Flutter client supports **Advanced Settings** when adding a server:

- **Resolve Host to IP**: `/etc/hosts`-style override when the URL hostname is not in public DNS
- **Skip TLS verification**: self-signed certificates
- **Custom HTTP headers**: Cloudflare Access and similar proxies

---

# 👥 User Roles

## 👑 Administrator

Full container visibility, user management, audit log access, and container control.

## 🛠 Staff Member

Container/Pods visibility is controlled with patterns such as:

```text
redis
backend-*
prod-*, *-app
^prod-.*$
```

Users only see containers matching their assigned rules.

---

# 🚀 Getting Started

## 🔑 First Login

DockLog creates the `admin` account on its first start and prints a random password once:

```bash
docker logs docklog 2>&1 | grep "First start"
```

You choose a new password when you sign in. To set the first password yourself, start DockLog with `ADMIN_PASSWORD` (at least 8 characters). Lost it? Run `docker exec docklog docklog reset-password admin 'NewSecurePass1'`.

---

## 🐳 Docker Compose (recommended)

```yaml
version: "3.8"

services:
  docklog:
    image: aimldev/docklog:latest
    container_name: docklog
    ports:
      - "8888:8000"
    environment:
      - SECRET_KEY=your-secure-key-here
      - DB_PATH=/app/data/docklog.db
      - CLIENT_ACCESS=strict
      - ENV=production
    volumes:
      - /var/run/docker.sock:/var/run/docker.sock
      - ./data:/app/data
    restart: unless-stopped
```

Or build locally from this repository:

```bash
docker compose up --build -d
```

Open **[http://localhost:8888](http://localhost:8888)**

### No-auth mode (development only)

```yaml
environment:
  - DISABLE_AUTH=true
```

---

## 🐳 Direct Docker Run

```bash
docker run -d \
  --name docklog \
  -p 8888:8000 \
  -v /var/run/docker.sock:/var/run/docker.sock \
  -v $(pwd)/data:/app/data \
  -e SECRET_KEY=your-secure-key-here \
  -e DB_PATH=/app/data/docklog.db \
  -e CLIENT_ACCESS=strict \
  --restart unless-stopped \
  aimldev/docklog:latest
```

---

## 🧑‍💻 Local Development

```bash
# Build frontend + backend
make build

# Install to PATH (optional)
make install          # -> /usr/local/bin/docklog
# or: go install .

# Run server (serves frontend/dist on :8000)
docklog
# same as: docklog server
```

### CLI commands

| Command                                | Description                                                     |
| -------------------------------------- | --------------------------------------------------------------- |
| `docklog`                              | Run full dashboard (default)                                    |
| `docklog server`                       | Full API + WebSockets + embedded Vue UI                         |
| `docklog agent`                        | Fleet agent mode (local UI + API). See [Several hosts](#several-hosts) |
| `docklog agent-only`                   | Headless agent (API/WebSockets only, no bundled UI)             |
| `docklog reset-password <user> <pass>` | Reset a user password in SQLite                                 |
| `docklog reset-2fa <user>`             | Turn off two-factor sign-in for a user who lost the phone       |
| `docklog config`                       | Print non-secret configuration                                  |
| `docklog version`                      | Print version                                                   |
| `docklog help [command]`               | Show help                                                       |

```bash
docklog help agent-only
docker exec docklog docklog reset-password admin 'NewSecurePass1'
```

Frontend dev server (separate terminal):

```bash
cd frontend && pnpm install && pnpm dev
```

Point the Vite dev proxy or API calls at `http://localhost:8000`. For unrestricted local API testing, set `CLIENT_ACCESS=off`.

---

# 🔒 Docker Socket Security

DockLog requires access to `/var/run/docker.sock`, which grants Docker API access to the application.

Recommended:

- Reverse proxy with TLS
- Firewall or VPN for admin access
- Strong passwords and rotated `SECRET_KEY`
- Keep `ALLOW_SHELL=false` unless explicitly needed

---

# 📚 Documentation

- [Official Website](https://www.docklog.dev)
- [Online Documentation & Guides](https://www.docklog.dev/docs)
- [Architecture Overview](docs/ARCHITECTURE.md)
- [Security & RBAC](docs/SECURITY.md)

---

# 📈 Performance

| Metric         | Value            |
| -------------- | ---------------- |
| RAM usage      | ~30–50 MB        |
| Log throughput | 10k+ lines/sec   |
| Deployment     | Single container |

---

# 🛣️ Roadmap

- External authentication providers

---

# 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Submit a pull request

---

# 📦 Docker Hub

[https://hub.docker.com/r/aimldev/docklog](https://hub.docker.com/r/aimldev/docklog)

---

# 🔓 License

MIT License. See [LICENSE](LICENSE).

---

Built for developers who want real-time Docker visibility without deploying an observability cathedral.
