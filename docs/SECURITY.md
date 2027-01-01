# Security & RBAC

DockLog is built with security as a first-class citizen. It implements a multi-layer security model to ensure that container management is both accessible and restricted.

## 🔑 Authentication

DockLog uses **JWT (JSON Web Tokens)** for stateless authentication.
- **Token Issue**: Tokens are issued upon successful login at `/api/token`.
- **Encryption**: Tokens are signed using the `SECRET_KEY` environment variable.
- **Expiry**: Access tokens are valid for 7 days and refresh tokens for 30 days. Permissions are read from the database on every request, so a permission change applies without a new login. Terminals, logs and stats that are already open close within about 10 seconds.

### Generating a Secure Secret Key
For production deployments, you **must** generate a unique secret key. You can use the following command:
```bash
openssl rand -base64 32
```
Pass this value to the `SECRET_KEY` environment variable.

## 🔐 Role-Based Access Control (RBAC)

Permissions are divided into three categories: **Visibility**, **Actions** and **System stats**. The server enforces all of them, and the web UI hides what an account cannot use.

### 1. Visibility (Regex Filtering)
Administrators can restrict which containers a user can see using **Allowed Containers** patterns.
- **Full Access**: `.*` (Regex for "everything")
- **Specific Match**: `redis` (Only matches the exact name)
- **Wildcard**: `backend*` (Matches `backend-api`, `backend-db`, etc.)
- **Multiple**: `api-*, db-*` (Comma-separated patterns)

The backend translates glob wildcards into anchored regex patterns to prevent accidental exposure.

### 2. Action Rights
Container actions use the same two-layer model as shell access:

1. **Server env**: the action must be enabled (`ALLOW_START`, `ALLOW_STOP`, `ALLOW_RESTART`, `ALLOW_DELETE`, `ALLOW_SHELL`).
2. **User DB flags**: every account (including administrators) also needs the matching `can_*` permission.

Action flags:
- `can_start`: Start stopped containers and pull a newer image (requires `ALLOW_START=true`).
- `can_stop`: Stop running containers (requires `ALLOW_STOP=true`).
- `can_restart`: Restart containers (requires `ALLOW_RESTART=true`).
- Container start commands and running processes are hidden from staff without `can_shell`, because a command line can contain a password.
- `can_delete`: Remove containers (requires `ALLOW_DELETE=true`). Recreating a container needs both `can_start` and `can_delete`.
- `can_shell`: Interactive shell (requires `ALLOW_SHELL=true` or `ALLOW_BASH=true`).

#### Compose stacks
Buttons for a whole stack need the same permissions as for a single container (**Update** needs `can_start` and `can_delete`), and act only on the containers that the user may see.

Opening, changing or deploying a Compose **file** is different: whoever can deploy one can mount any folder of the server. So it is full access to the server and needs all of these:
- `ALLOW_COMPOSE=true` on the server where the stack runs (off by default)
- an administrator account with the start, stop, restart and delete permissions, and their `ALLOW_*` settings
- sign-in turned on (not with `DISABLE_AUTH`)

Everyone else sees a description made from the containers they may see, with values of variables hidden without the Shell permission.

DockLog reads and writes only the `.yml` and `.yaml` files that the containers of a stack name, only if they are Compose files, and never those in system folders. It does this in a short-lived container of its own image that has just the folders of that stack. It never shows `.env` files, and its own settings are not available to a Compose file. The audit log records who opened, changed or deployed a file, but not what is in it. Files of stacks made in DockLog are in the data volume and are not encrypted.

### 3. System Stats
Host-level data is hidden from staff accounts unless an administrator grants **System stats** (`can_view_system`) under **Users**. Administrators always have it. It covers:
- The System Health page and the history of host CPU, memory and disk usage
- Docker Storage (disk usage, images, volumes and networks)
- Swarm nodes
- DockLog database and Docker engine details

The live CPU, memory and disk figures in the page header are not part of it: every signed-in user sees them.

Pruning storage or deleting an image, volume or network needs `can_view_system`, `can_delete` and `ALLOW_DELETE=true`. This applies to administrators too.

Compacting the database, updating DockLog and saving the shared default preferences are for administrators only.

## 🔑 Single Sign-On

With `OIDC_ISSUER_URL` and `OIDC_CLIENT_ID`, users can sign in through an OpenID Connect provider (authorization code flow with PKCE, state and nonce). The README lists the settings.
- Accounts are recognized by the provider's permanent user ID, not by name.
- A sign-in never takes over an existing DockLog account, unless `OIDC_LINK_BY_USERNAME=true`.
- New accounts see no container until an administrator allows some.
- Removing someone at the provider stops new sign-ins, but an open DockLog session can last up to 7 days, or 30 days in the mobile app. Deactivate the account under **Users** to end it at once. Administrators created by single sign-on can be deactivated or deleted too.

## 🖧 Several Hosts

The main DockLog signs a token for every request to an agent, valid for one minute, with the user's name and permissions. The agent checks it with `DOCKLOG_AGENT_SECRET`, applies the same rules as for its own users, and writes `<user>@main` to its audit log. The user's own token, cookies and password never leave the main DockLog. The shared secret gives administrator access to the agent, so keep it as safe as `SECRET_KEY`, and encrypt the connection.

## 📱 Two-factor sign-in

Users with a password can turn on codes from an authenticator app (TOTP, RFC 6238). The secret is encrypted with `SECRET_KEY`, and the ten recovery codes are saved only as hashes. Every code works once. Ten wrong codes within 15 minutes lock the second step of that account for a while, whatever address they come from. Turning it on or off needs the password. Accounts that sign in with single sign-on use the second step of their provider.

Lost the phone and the codes? An administrator can turn it off on the Users page, or on the server:

```bash
docker exec docklog docklog reset-2fa admin
```

If `SECRET_KEY` changes, codes from the app no longer work. Use a recovery code or the command above, then set it up again.

## 🔑 API tokens

A token acts as the user who created it, with the rights that the user has now. Read-only tokens can only read. No token can open live streams or a shell, or change users, passwords, tokens or hosts, or make or restore a backup. DockLog saves only a hash of each token. Changing the password does not end a token: delete it in Settings. An administrator deletes all tokens of a user with **Sign out everywhere** on the Users page; deactivating the user stops them too.

## 💾 Backups

Only administrators can make or restore a backup, and not while sign-in is turned off. The file holds password hashes and every saved secret, so it is encrypted with AES-256-GCM, with a key made from the password by Argon2id. Whoever has the file and its password has everything that DockLog knows. Restoring encrypts the secrets again with the `SECRET_KEY` of the new server, ends all sessions, and keeps the replaced database as `docklog.db.before-restore`. Both actions are in the audit log.

## 📦 Registry sign-ins

Only administrators can save a sign-in for a private registry. DockLog tests it, encrypts the password with a key made from `SECRET_KEY`, and never shows it again. Everyone who may start containers can pull with it, but only the images that their containers already use. Use an access token that may only read images.

## 💾 Saved Logs

With `LOG_ARCHIVE=true`, DockLog writes container logs to `log-archive` next to its database. The files are not encrypted, so protect the data volume. A user can open the saved log of a removed container only if its name matches one of their patterns.

## 🕵️ Audit Logging

DockLog records all sensitive actions in the `audit_logs` table. Entries are deleted after 90 days; set `AUDIT_RETENTION_DAYS` to keep them for a shorter or longer time.
Each entry includes:
- **Timestamp**
- **User ID & Username**
- **Action Performed** (e.g., `START`, `STOP`, `RESET_PASSWORD`)
- **Target Resource** (Container ID or Name)
- **Status** (Success/Failure/Forbidden)

Administrators can view these logs directly in the **Admin Panel**.

## 🛡️ Best Practices

1.  **Reverse Proxy**: Always run DockLog behind a reverse proxy (Nginx, Traefik, Caddy) to handle SSL/TLS termination.
2.  **Docker Socket**: Be careful with mounting the Docker socket. Only expose DockLog to trusted networks or use a VPN.
3.  **Password Policy**: Minimum 8 characters. First login requires a password change. The first `admin` password is random and printed once in the log, or taken from `ADMIN_PASSWORD`.

### Emergency password reset (CLI)

If an administrator is locked out, reset the password from the host (do not use `sqlite3` on the live DB; the server holds a write lock):

```bash
docker exec docklog docklog reset-password admin 'YourNewPassword123'
```

If the database is locked, stop the service and run a one-off container with the same `DB_PATH` volume, then start again.

### Outbound notifications (Slack / Teams)

Admins configure webhooks in the dashboard under **Notifications**. Settings are saved in SQLite.

### Other hosts

Whoever has the secret of a host has full access to its agent. Only administrators can add, test, edit or remove hosts, and not while sign-in is turned off (`DISABLE_AUTH`). A saved secret is encrypted in the database with a key made from `SECRET_KEY`, and is never sent back to the browser or written to a log. Changes are in the audit log.

## 🌐 Client Access Control

DockLog rejects direct `/api` and `/ws` calls from arbitrary browser origins.

| Client | Requirements |
| --- | --- |
| Vue web UI (browser) | `X-DockLog-Client: web` + `Origin` or `Referer` matching the server or `ALLOWED_ORIGINS` |
| Native mobile app (Flutter, Android/iOS) | No browser Origin; JWT authentication after login |
| WebSocket (Vue UI in browser) | Valid Origin (browsers cannot set custom WS headers) |
| WebSocket (native mobile app) | No Origin + JWT subprotocol |

The Flutter app (`com.docklog.app`) is **native mobile only**. It is not a web client. Do not use Flutter Web; use the bundled Vue dashboard in the browser.

Environment variables:

- `CLIENT_ACCESS=strict`: default; set `off` only for local debugging
- `ALLOWED_ORIGINS`: comma-separated extra web origins
- `TRUST_PROXY=true`: honor `X-Forwarded-Host` / `X-Forwarded-Proto` (only when behind a trusted reverse proxy)
- `ENV=production`: disables localhost origin bypass

DockLog also sends standard security headers (CSP, `X-Frame-Options`, etc.) on all responses.

Native mobile apps connect with JWT after login (no browser Origin). Mobile setup docs belong in your private Flutter repo.
