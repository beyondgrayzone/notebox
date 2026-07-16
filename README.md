NoteBox is a single-binary Go application. It uses flags and environment variables for configuration and includes specific sub-commands for maintenance.

---

### 1. External CLI Dependencies
NoteBox is designed to be self-contained. 
*   `Git:` Although it features a "Git Backup" system, it uses the `go-git` library. You `do not` need the `git` binary installed on your system path for backups to work.
*   `Database:` It uses an embedded `SQLite` (via `modernc.org/sqlite`), so no external database CLI or service is required.

---

### 2. Primary Sub-commands

#### `notebox` (Default)
Starts the wiki HTTP server. This is the primary mode of operation.

#### `notebox reset-admin-password`
Used when an admin is locked out.
*   `Logic:` It opens the `users.db` in the data directory, identifies the admin, generates a new random 16-character password, and prints it to the console.
*   `Outcome:` Overwrites the existing admin password in the database.

#### `notebox --help`
Prints the usage string and exits.

---

### 3. Detailed Flag & Configuration Reference

NoteBox follows a priority hierarchy: `CLI Flag > Environment Variable > Default Value.`

| Category | Flag | Environment Variable | Description |
| :--- | :--- | :--- | :--- |
| `Networking` | `--host` | `NOTEBOX_HOST` | IP to bind to (default: `127.0.0.1`). |
| | `--port` | `NOTEBOX_PORT` | Port to listen on (default: `8080`). |
| | `--unix-socket` | `NOTEBOX_UNIX_SOCKET` | Path to a unix socket (overrides host/port). |
| | `--base-path` | `NOTEBOX_BASE_PATH` | URL prefix (e.g., `/wiki`) for reverse proxies. |
| `Security` | `--jwt-secret` | `NOTEBOX_JWT_SECRET` | `Required.` Key used to sign login tokens. |
| | `--admin-password` | `NOTEBOX_ADMIN_PASSWORD` | `Required` for first-time setup to create the admin. |
| | `--disable-auth` | `NOTEBOX_DISABLE_AUTH` | Removes all login requirements (Dangerous). |
| | `--allow-insecure` | `NOTEBOX_ALLOW_INSECURE` | Allows cookies over non-HTTPS connections. |
| | `--trusted-proxy-ips`| `NOTEBOX_TRUSTED_PROXY_IPS`| CIDR list (e.g. `10.0.0.0/8`) for proxy headers. |
| `Features` | `--enable-revision` | `NOTEBOX_ENABLE_REVISION` | Enables page history/snapshots. |
| | `--enable-link-refactor`| `NOTEBOX_ENABLE_LINK_REFACTOR`| Enables automatic link updating on page rename. |
| | `--git-backup` | `NOTEBOX_GIT_BACKUP` | Enables automatic git commits of the data. |
| `Storage` | `--data-dir` | `NOTEBOX_DATA_DIR` | Where notes/DBs are stored (default: `./data`). |
| | `--max-asset-upload-size`| `NOTEBOX_MAX_ASSET_UPLOAD_SIZE`| Max file size (e.g., `100MB`). |

---

### 4. CLI Examples & Outcomes

#### Example A: The "Standard" Production Launch
This setup is used for a secure, feature-rich instance behind a reverse proxy.

```bash
notebox \
  --jwt-secret "a-very-long-random-string-here" \
  --admin-password "change-me-immediately" \
  --port 3030 \
  --enable-revision \
  --enable-link-refactor \
  --public-access
```
*   `Outcome:` 
    *   Server starts on port `3030`.
    *   The admin account is initialized with the provided password.
    *   `Public Access:` Anyone can read the wiki, but only logged-in users can edit.
    *   `Persistence:` Every edit creates a revision snapshot, allowing users to view history or rollback.
    *   `Refactor:` If a user renames a page, NoteBox will offer to update all Markdown links pointing to that page.

#### Example B: Automated Git Backups
NoteBox can act as a Git client to keep your notes synced to a remote repository (like GitHub or GitLab).

```bash
export NOTEBOX_GIT_BACKUP_SSH_KEY="$(cat ~/.ssh/id_ed25519)"
notebox \
  --jwt-secret "secret" \
  --admin-password "pass" \
  --git-backup \
  --git-backup-remote "git@github.com:username/my-wiki-backup.git" \
  --git-backup-interval "30m" \
  --git-backup-ssh-known-hosts "/home/user/.ssh/known_hosts"
```
*   `Outcome:` 
    *   Every 30 minutes, NoteBox scans for changes in the `root/` and `assets/` folders.
    *   If changes are found, it creates a git commit with the message `backup: <timestamp>`.
    *   It uses the provided SSH key to push the commits to the GitHub repository automatically.

#### Example C: Reverse Proxy Authentication (SSO)
Useful for corporate environments where NoteBox sits behind an auth-proxy (like Authelia or Tailscale Funnel).

```bash
notebox \
  --jwt-secret "secret" \
  --admin-password "pass" \
  --enable-http-remote-user \
  --http-remote-user-header-name "Remote-User" \
  --trusted-proxy-ips "127.0.0.1,192.168.1.0/24" \
  --logout-url "https://sso.example.com/logout"
```
*   `Outcome:` 
    *   NoteBox trusts the IP range `192.168.1.0/24`.
    *   If the proxy sends a header `Remote-User: john`, NoteBox automatically logs the user in as `john` without asking for a password.
    *   Clicking "Logout" in NoteBox redirects the user to the SSO logout page.

#### Example D: Monitoring and Metrics
For DevOps/SREs who want to monitor performance via Prometheus.

```bash
notebox \
  --jwt-secret "secret" \
  --admin-password "pass" \
  --enable-metrics \
  --metrics-port 9091 \
  --metrics-host "0.0.0.0"
```
*   `Outcome:` 
    *   A second HTTP server starts on port `9091`.
    *   Accessing `http://<ip>:9091/metrics` provides data on request counts, latency, database side-effects, and search indexing status in Prometheus format.
