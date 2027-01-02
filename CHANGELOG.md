# Changelog

All notable changes to **DockLog** will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

---

## [Unreleased]

### ⚠️ Before you update
- **Compose files**: Opening, changing and deploying Compose files is off by default. Set `ALLOW_COMPOSE=true` to turn it on. It gives administrators full access to the server, see [Security](docs/SECURITY.md).

### ✨ Added
- **Compose page**: Shows every Compose stack with its services, on one or all hosts. Start, stop, restart, update or delete a whole stack. A user acts only on the containers they may see, with the same permissions as for a single container.
- **Compose files**: With `ALLOW_COMPOSE=true`, administrators can open, edit and deploy the Compose file of a stack, and make new stacks. DockLog checks the file before it replaces the old one, keeps `.env` files and relative folders working, and needs no extra mounts. The image now contains the Docker CLI and Compose.
- **Add hosts in Settings**: Administrators can add, test, edit and remove other Docker hosts under Settings > Hosts, without editing the Compose file or restarting. DockLog makes the secret and gives the command for the other server. Hosts in `DOCKLOG_HOSTS` keep working.
- **Sign-ins in the audit log**: Successful and refused sign-ins are recorded with the address they came from. Refused ones go to channels that receive security events. A name that is no account is stored as "unknown", because people type passwords into the wrong field.
- **Mute alerts**: Hold back the alerts and notifications about a container, a name pattern or everything for a while, under Alerts > Muted. Muted alerts stay in the history.
- **Actions on several containers**: Tick containers in the list to start, stop, restart or delete them together, also across hosts.
- **Update overview**: Containers > Updates lists every container with a newer image, on all hosts, and updates it with one click. DockLog checks once a day (`UPDATE_CHECK_INTERVAL`) and can tell your notification channels ("Version updates").
- **Private registries**: Settings > Registries keeps a sign-in per registry. Pulls, update checks and Compose stacks use it.
- **Alerts for hosts**: New alert source "Host" warns when a host does not answer or when its disk, CPU or memory use is high. The main DockLog checks all hosts. Four ready-made rules are in the list, switched off.
- **Email, Telegram and ntfy**: Three more ways to get notifications and alerts. Passwords and tokens are saved encrypted.
- **Backup and restore**: Settings > Backup saves users, settings, rules and history in one encrypted file, and restores it on the same or another server.
- **Two-factor sign-in**: under **Settings → Security & Auth**, each user can require a code from an authenticator app in addition to the password. Ten recovery codes help when the phone is lost. Administrators can turn it off for a user, and `docklog reset-2fa <user>` does so on the server.
- **Sign out everywhere**: end all your other sessions in Settings, or those of a user on the Users page.
- **API tokens**: each user can create tokens for scripts under **Settings → Security & Auth**, read only by default, with an end date.
- **Prometheus**: `/metrics` reports the state, CPU and memory of every container, and CPU, memory and disk of every host.
- **Readable JSON logs**: lines that are JSON show their level, message and fields. Click the arrow for the whole object, or turn it off under **Settings → Logs Stream**.
- **Alert rules for all hosts**: switch on **On all hosts** in a rule of the main DockLog, and every other host applies it too. The alerts go to the channels of the main DockLog and into its history. The other hosts need this version.
- **Search several containers**: **Logs → Search several containers** finds a text or a level in the logs of all or chosen containers, on all hosts, in one list sorted by time.
- **Smaller image for agents**: tags that end in `-agent`, such as `latest-agent`, come without Docker Compose and are about half the download. The **Add host** command uses them. Existing agents keep working with the normal tag.
- **Usage bars in the header**: CPU, memory and disk show a bar that turns yellow from 75% and red from 90%.

### 🐛 Fixes
- **Docker Storage**: The page no longer fails with error 502 on servers where Docker needs more than 10 seconds to measure its disk usage. DockLog measures in the background, once at a time, and the page waits for the result.
- **Docker Storage opens at once**: The page shows the last numbers with their time, also after a restart, and measures again in the background when they are older than 10 minutes.
- **Lighter on CPU and memory**: Pages with live container figures stop asking for them while their browser tab is in the background. With more than 20 containers, live figures refresh every 5 to 15 seconds, depending on how many there are. Searching logs by level and log alerts need much less CPU, and the 24-hour history about 40% less memory.
- **Fewer questions to Docker and Kubernetes**: Users and background checks share one container list and the container details, which DockLog drops as soon as Docker reports a change. Swarm and Kubernetes lists are shared for 4 seconds. Permissions are still checked on every request, and actions always look at the real container.
- **Host name in alerts**: Alerts name the real Docker host, or `DOCKLOG_HOST_NAME`, instead of the container ID of DockLog.
- The log and the test result no longer contain the full webhook address when a delivery fails.
- The **About** page shows the current version next to the new one again when an update is available.

### 🔧 Changed
- **Dashboard**: The bar with the number of tiles and the link to the full list stays at the bottom of the page when there are few tiles.
- The level of a JSON log line comes from its level field, so `"error": null` no longer marks a line as an error. This applies to the log level filter too.
- Before an image is published, DockLog is now started and used in a real browser: first sign-in, two-factor sign-in, containers, logs, alert rules and every page. The Kubernetes code is tested against a pretend cluster. Run the browser tests yourself with `make test-browser`.

---

## [1.2.0] - Unreleased

### ⚠️ Before you update
- **Docker tags**: `latest` now moves only when a version is released. Pushes to `main` publish `edge`, beta branches publish `beta`.
- **Kubernetes**: `docker-compose.yaml` no longer mounts `~/.kube`. Start with `docker compose -f docker-compose.yaml -f docker-compose.k8s.yaml up -d`.
- **First admin**: A new install no longer uses a fixed password. It prints a random one in the log once, or takes `ADMIN_PASSWORD`. Existing accounts are unchanged.
- **First start**: The database is compacted once, which can take a while for a large file.

### ✨ Added
- **Whole-log search**: Search every line of a container, Swarm service or pod on the server, with regex, level and time filters.
- **Several channels per type**: Notifications can go to more than one Slack, Teams, Discord or custom channel, each with a name and its own events. Alert rules pick the channels they use.
- **Saved logs**: With `LOG_ARCHIVE=true`, DockLog keeps a compressed copy of Docker container logs, so they stay searchable after a container is recreated or removed. Limited by `LOG_ARCHIVE_DAYS` (14) and `LOG_ARCHIVE_MAX_MB` (1024).
- **Several hosts**: The main DockLog shows other Docker hosts that run DockLog as an agent, one at a time or in one container list. Set `DOCKLOG_HOSTS` there and `DOCKLOG_AGENT_SECRET` on the agents.
- **Single sign-on**: Users can sign in through any OpenID Connect provider. Set `OIDC_ISSUER_URL` and `OIDC_CLIENT_ID`; groups can limit who gets in and who is an administrator.
- **Compose projects**: The container list can be grouped by Compose project.
- **Health check**: `/healthz` and a Docker `HEALTHCHECK` show when DockLog is stuck.
- **Peaks in charts**: The last 24 hours are kept minute by minute, and older averages keep their peak.
- **Retention**: `AUDIT_RETENTION_DAYS` (90) limits the audit log and the alert history. `STATS_RETENTION_DAYS` (7) is now documented.
- **Swarm secrets and configs**: Listed by name for users with the System stats permission.
- **System stats in the header**: Live CPU, memory and disk use of the selected host on every page and screen size, for every signed-in user.

### 🔧 Changed
- **Default data volume**: The image keeps its data in `/app/data` even when no volume or `DB_PATH` is given.
- **Database size**: The file now shrinks after old rows are deleted.
- **Fonts**: Served by DockLog, so the interface needs no internet access.
- **Access checks**: All container, service and pod routes share one check, covered by a test.
- **Releases**: Tests run before an image is published.
- **Code**: The five largest screens (Settings, container details, layout, alerts and users) are split into smaller files. They look and work as before.
- **Password form**: It is empty each time it opens.
- **Dashboard design**: Shows up to 10 containers, services, pods or deployments as tiles, with problems first and then the busiest. Filter by status, open logs, start or restart from a tile, or go to the full list. CPU and memory come from the stored values, so the page adds no load on Docker.
- **Dashboard**: The Docker Storage card is gone, and the dashboard no longer asks Docker for its disk usage, which is slow and costs CPU on hosts with many images. It is still under Settings > Docker Storage.
- **Docker Storage**: Tells administrators to set `ALLOW_DELETE=true` when delete and prune are turned off on the server.
- **Phones and tablets**: Containers, users, audit entries, Swarm and Kubernetes lists are compact cards instead of tables that scroll sideways. Buttons are larger on touch screens, fields no longer zoom the page on iPhones, tapping a container opens it instead of a hover card, and Logs and Shell have the menu.
- **Shell**: Opens bash where the image has it and sh everywhere else, instead of always bash.
- **Docker library**: The old `github.com/docker/docker` module and its open security alerts are gone.

### 🐛 Fixes
- **Recreate after a pull**: The new container uses the new image's default variables, start command, health check and labels. It kept those of the old image before. Values you set yourself stay.
- **Restricted Kubernetes users**: A pattern such as `prod/api-*` now lists those pods. It showed nothing before.
- **Failed pulls**: A pull that Docker refuses at once, for example for a missing tag, is now in the audit log too.
- **Container list**: A long image id no longer pushes the action buttons out of view.
- **Unhealthy containers**: The container list, dashboard and container page now show a failing health check.
- **Audit log**: Start, stop, restart, remove and recreate in DockLog are logged once, not a second time as "docker".
- **Prune**: The buttons and dialogs name exactly what is removed. Volumes are kept unless chosen, "Include all unused images" is respected, and failures are reported.
- **Docker outage**: Pages say that Docker is not answering and recover by themselves, instead of showing no containers.
- **Log colours**: Error and warning colours use the same rules as the level filter.
- **Stream labels**: STDOUT and STDERR come from Docker, not from words in the line.
- **Phone layout**: The search button, settings, Swarm tabs, log viewer, column menu, search results and user list fit the screen.
- **Paused containers**: Start resumes them. Docker refused it before.
- **Compose projects**: The arrow of a closed project points the right way.
- **Unreachable host**: Its pages load by themselves once the host answers again.
- **Notifications**: The readiness list no longer shows steps as done while delivery is off.
- **Swarm**: Replica counts stay on one line, and the full image name of a service is shown.
- **Shell**: Uses light colours in the light theme from the start.
- **Password change**: DockLog asks you to sign in again, because a new password ends every session.

---

## [1.1.1] - Unreleased

### 🔐 Access Control
- **System stats permission**: Host stats, System Health, Docker Storage, Swarm nodes and instance details are now visible only to administrators and to staff granted the new **System stats** permission (`can_view_system`, off by default). The API and `/ws/system-stats` enforce it.
- **Buttons follow permissions**: Prune, delete, pull, recreate, update and vacuum controls appear only for accounts allowed to use them.
- **Pull and recreate**: Now check `ALLOW_START` / `ALLOW_DELETE`, the user's permissions and their allowed containers, and are written to the audit log.
- **Prune and storage delete**: Fixed the `ALLOW_DELETE` check, which always refused staff and was skipped for administrators. It now applies to every account.
- **Admin-only operations**: Compacting the database and saving the shared default preferences now need an administrator. Other users keep their preferences in their own browser.
- **Swarm and Kubernetes totals**: Overview counts now include only the resources a restricted user can open.
- **Swarm service details**: Environment values from a service's previous version are now masked too, and refused scale or delete attempts are written to the audit log.
- **Open sessions**: Terminals, logs and stats that are already open now close within about 10 seconds when the user's access is removed.
- **Environment values**: The container details API returned the unmasked values to every user next to the masked ones. They are now removed.
- **Commands and processes**: Start commands, health checks and running processes are now shown only to administrators and users with the Shell permission, because they can contain passwords.
- **Your permissions**: Settings > Security now lists what the signed-in account can do, instead of the server-wide switches.
- **Process list**: The container page now loads running processes on open. A startup error stopped it before.
- **Blank container pattern**: A new restricted user with no pattern now sees no containers instead of all of them.

### 🐛 Fixes
- **Dashboard Docker Storage**: The storage card now appears for users who can view system stats. It never appeared before.
- **Recreate**: Rolls back if the new container fails, and keeps networks and anonymous volumes.
- **Self-update**: Runs through a helper container and rolls back if the new version exits.
- **SECRET_KEY**: The public default values are replaced by a generated key stored next to the database.
- **Passwords**: Passwords over 72 bytes are rejected.
- **Microsoft Teams**: Teams Workflows webhooks are accepted and sent as Adaptive Cards.
- **Restart alerts**: Containers restarted by their Docker restart policy now count as restarts, so restart loop rules fire.
- **Recovery alerts**: Sent when a container passes its health check again, or stays up for two minutes after a crash.
- **Unhealthy alerts**: A container that is already unhealthy at its first check now raises an alert.
- **Label rules**: Alert rules limited by label now match start, stop, exit, restart and out-of-memory events.
- **Log alerts**: Case-insensitive patterns keep the meaning of `\D`, `\W` and `\S`, invalid patterns are refused, and logs are followed again after a restart without repeating old lines.
- **CPU and memory alerts**: Use the live one-minute readings. Memory is compared with the host total when a container has no limit, and a changed reading no longer bypasses the cooldown.
- **Kubernetes alerts**: Crash loop, image pull and out-of-memory rules now fire, and old events are not sent again.
- **Memory readings**: Page cache is left out on cgroup v2 hosts, so values match `docker stats`.
- **Pull Image**: A failed pull is now reported and written to the audit log as an error.
- **Kubernetes pods**: Stop and restart use the pod's own grace period, and are refused for pods that nothing would recreate.
- **Shell**: Accented characters, symbols and emoji no longer close the session.
- **Log search**: Searching for words such as `span` or `class` no longer breaks the log lines.
- **Container networks**: Removed the "IPs in use" value, which was not a real count.
- **Database**: Writes wait up to five seconds for a lock instead of failing. `DB_PATH=:memory:` no longer loses tables.
- **Version**: The version set at build time is now the one DockLog reports.

---

## [1.1.0] - 2026-11-19

### 🐝 New Features
- **Docker Storage & Prune (Settings)**: Added a dedicated **Docker Storage** tab in Settings (`/settings?tab=storage`) showing `docker system df` usage (Images, Containers, Volumes, Build Cache), breakdown bar, multi-select & preset prune (`Safe Cleanup`, `Images Only`, `Volumes Only`, `Unused Networks`, `Prune All`), confirmation modals, recent cleanup history, and an **Images / Volumes / Networks Explorer** with individual delete.
- **Dynamic Container Table Columns**: Added a column picker in the Containers toolbar (`Image`, `CPU`, `Memory`, `Uptime`, `Network`, `Disk I/O`, `Ports`, `Created`, `Status`) persisted in `localStorage`, with real-time WebSocket stats (`/ws/containers-stats`) including Network & Disk I/O totals and 1-minute averages.
- **Live Container Processes (`docker top`)**: Added a **Processes** tab in Container Details (`GET /api/containers/:id/top`) to inspect running processes inside a container.
- **Image Pull & Container Recreate**: Added **Pull Image** (`POST /api/containers/:id/pull-update`) and **Recreate** (`POST /api/containers/:id/recreate`) actions in Container Details when a registry update is available.
- **DockLog Self-Update (Settings)**: Added version/update badges and an **Update Latest** action (`POST /api/system/self-update`) in **Settings → About DockLog** with automatic rollback on failure.
- **Logs Quick Navigation**: Added Container Details, Metrics, and Shell shortcuts to `ContainerHoverCard` and `LogViewer`.
- **Smart Resume Auto-Scroll & Settings UX**: Fixed `LogViewer` auto-scroll race when switching containers, tab-switch scroll-to-top, light-theme contrast in Docker Storage, and full-viewport modal teleports.
- **Docker Swarm Orchestration**: Added cluster detection and management for Swarm mode with dedicated views (`/swarm` and `/swarm/services/:id`).
- **Swarm Services & Task Management**: Added service inspection, replica count scaling with RBAC checks, node assignment tracking, and task status monitoring.
- **Aggregated Swarm Service Logs**: Implemented real-time WebSocket log streaming aggregated across all running task replicas of a Swarm service.
- **Fleet Overview Dashboard**: Added cluster-wide node status overview with availability controls (`active`, `pause`, `drain`) and replica health breakdown.
- **Service & Container Hover Cards**: Added instant metadata preview cards displaying container image digests, ports, status, and node placement without page navigation.
- **In-Memory Metric Ring Buffer**: Implemented a 24-hour circular ring buffer holding 30-second live metrics entirely in memory (~2 MB RAM), avoiding continuous database writes.
- **Hourly Metric Downsampling**: Added 1-hour aggregate rollups (min, avg, max) written to SQLite, reducing database row growth by 99.2% (24 rows/day per container).
- **Automated Database Maintenance**: Configured SQLite `incremental_vacuum` and automatic 7-day retention cleanup jobs to release unused disk pages back to the operating system.
- **Database Health & Compaction Controls**: Added live SQLite file size inspection (`GET /api/system/db-stats`) and a manual compaction trigger (`POST /api/system/vacuum`) in Settings.
- **Dynamic Application Versioning**: Implemented dynamic version injection across backend Go code, CLI flags, Docker runtime environments, and frontend interfaces.
- **In-App Update Checker**: Added GitHub Releases API verification with 15-minute caching to detect new releases and prompt administrators in the UI.
- **Time-Tagged Peak Indicators**: Added exact timestamp indicators to Peak CPU Spike and Peak Memory summary cards in the System Health view.
- **Container Specs Caching**: Added in-memory TTL caching for container inspect calls to reduce Docker daemon socket load during polling.
- **Off-Screen Log Virtualization**: Added CSS `content-visibility: auto` to offload rendering of non-visible log lines during high-throughput log streaming.

### 🛠️ Bug Fixes
- **Health Timeline Timezone Offset**: Formatted `/api/system/history` timestamps as RFC 3339 UTC strings, fixing an issue where local browser timezone offsets filtered out data points in 1H, 6H, 12H, and Custom range filters.
- **Settings Brand Badge Wrapping**: Fixed title layout in Settings so the version tag stays aligned horizontally beside the brand name on the same line.
- **Active Navigation Indicator**: Replaced inset box-shadow styling on active sidebar links with a vertical accent indicator to prevent distorted corner borders.
- **Background Resource Usage**: Added `document.hidden` guards across containers, swarm, and Kubernetes polling loops to stop background HTTP requests when the browser tab is hidden or minimized.
- **WebSocket Reconnection Backoff**: Added exponential backoff and connection state banners to prevent reconnection loops during network drops.

---

## [1.0.1] - 2026-11-19

### ☸️ New Features
- **Kubernetes Cluster Support**: Added namespace discovery and pod listings for Kubernetes and Hybrid (Docker + K8s) modes.
- **Pod Details View**: Added status inspection, nested container breakdowns, cluster event feeds, live pod logs, and integrated shell access.
- **Runtime Mode Switcher**: Added navigation controls to toggle between Docker, Kubernetes, or Combined Fleet views.
- **Time-Range Log Export**: Added filtering and file export for container log streams over selected date and time intervals.

### 🛠️ Bug Fixes
- **Date Range Validation**: Enforced start and end date requirements before allowing custom log export requests.
- **ANSI Color Highlighting**: Corrected log severity highlight offsets on lines containing ANSI color sequences.
- **Pod Table Layout**: Fixed column alignment and header positioning on smaller screen sizes.

---

## [1.0.0] - 2026-11-18

### 🚀 New Features
- **Docker Log Streaming**: Real-time WebSocket log streaming for standalone Docker containers (stdout/stderr).
- **Interactive Shell**: In-browser interactive terminal execution using `xterm.js`.
- **Role-Based Access Control**: RBAC user accounts, restricted container access permissions, and session management.
- **Audit Logging**: Structured audit trail recording administrative and authentication events.
- **Alert Notifications**: Outbound webhook integrations for Slack, Discord, Microsoft Teams, and custom HTTP endpoints.
