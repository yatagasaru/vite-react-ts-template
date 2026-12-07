<div align="center">

# Vite React TypeScript Template

**A full-stack React + TypeScript + Go template that ships as a single binary.**

Build your app with React 19, Vite 7, TailwindCSS 4, and Shadcn-UI on the front end, backed by embedded [PocketBase](https://pocketbase.io) and Go migrations in one static binary.

[![Release](https://img.shields.io/github/v/release/owner/app?style=flat-square)](https://github.com/owner/app/releases/latest)
[![CI](https://img.shields.io/github/actions/workflow/status/owner/app/ci.yml?style=flat-square&label=CI)](https://github.com/owner/app/actions/workflows/ci.yml)
[![Docker](https://img.shields.io/badge/ghcr.io-owner%2Fapp-blue?style=flat-square&logo=docker)](https://github.com/owner/app/pkgs/container/app)
[![License](https://img.shields.io/github/license/owner/app?style=flat-square)](LICENSE)

Badges and release URLs point at the placeholder `owner/app` - see [Customizing this Template](#customizing-this-template-rename-checklist).

</div>

---

## Features

- **Single static Go binary:** the compiled SPA is embedded with `go:embed` and PocketBase (API, realtime, files, admin UI) is embedded as a Go library - no external database, web server, or static file host.
- **Modern React stack:** React 19, Vite 7, TypeScript 5.8, TailwindCSS 4, Shadcn-UI, Jotai, and React Query.
- **Embedded PocketBase v0.42.3:** Go migrations as the schema source of truth, plus TypeScript types generated from the live schema.
- **One toolchain, one workflow:** `mise.toml` pins Go, Bun, golangci-lint, GoReleaser, and Lefthook and defines every task; `lefthook` formats and lints staged files on commit.
- **Production pipeline included:** a 3-exit Dockerfile, GoReleaser archives, a multi-arch GHCR image, and GitHub Actions CI and release workflows.

## Contents

- [Customizing this Template (Rename Checklist)](#customizing-this-template-rename-checklist)
- [Quick Start (Docker)](#quick-start-docker)
- [Quick Start (Binary & Systemd)](#quick-start-binary--systemd)
- [First Login](#first-login)
- [Configuration](#configuration)
- [Reverse Proxy & TLS](#reverse-proxy--tls)
- [Backups & Upgrading](#backups--upgrading)
- [CLI Reference](#cli-reference)
- [Development](#development)
- [License](#license)

---

## Customizing this Template (Rename Checklist)

Every placeholder is deliberately generic, so a clone can be renamed in a few mechanical steps. The binary and project name is `app`, the Go module is `app/server`, env vars use the `APP_` prefix, and images/URLs point at `owner/app`. Update each row below, then run `mise run lint && mise run test && mise run build:release`.

| Placeholder | Files to update | What to change |
| --- | --- | --- |
| Go module (`app/server`) | `server/go.mod`<br>`server/main.go`<br>`server/internal/cmds/info.go` | Rename the `module` line and every `app/server/...` import path |
| Binary and project name (`app`) | `mise.toml` (`dev:db`)<br>`.goreleaser.yaml` (`project_name`, `binary`)<br>`server/scripts/build-release.sh`<br>`.github/workflows/ci.yml`<br>`server/Dockerfile` (`-o /app`, `/app/app`, `COPY app`, `COPY $TARGETPLATFORM/app`)<br>`.dockerignore` (`server/app`)<br>`docker-compose.yml` (service)<br>`docker-compose-prod.yml` (service, `container_name`)<br>`server/internal/cmds/info.go` (`app version:`)<br>`server/pb_public/index.html` (`<title>`) | Rename the binary, the Go build output, the Docker image path, the compose service and container, and the placeholder page title |
| Env var prefix (`APP_HTTP`, `APP_DIR`) | `server/internal/envcfg/envcfg.go`<br>`server/internal/envcfg/envcfg_test.go`<br>`server/internal/cmds/help.go`<br>`server/Dockerfile` (`ENV`) | Rename both env vars consistently (code, tests, help text, image defaults) |
| Container image (`ghcr.io/owner/app`) | `.goreleaser.yaml` (`images`, `org.opencontainers.image.source`)<br>`docker-compose-prod.yml` (`image`)<br>`README.md` (Docker badge) | Point at your registry namespace and repository |
| Repository URL (`https://github.com/owner/app`) | `.goreleaser.yaml` (`org.opencontainers.image.source`)<br>`README.md` (badges and release URLs) | Point at your GitHub repository |
| Client metadata | `client/package.json` (`"name"`)<br>`client/index.html` (`<title>`) | Rename the bun package and the browser tab title |
| Default superuser (`admin@local.gg` / `admin123`) | `server/migrations/1700000000_initial_superuser.go`<br>`client/.env.example`<br>`.github/workflows/ci.yml` (`ci@app.local`, optional) | Choose your own seeded credentials (and keep the typegen example in sync) |
| License holder | `LICENSE` | Update the copyright year and holder |

> [!TIP]
> Grep for the placeholders before you start: `git grep -n -e app/server -e owner/app -e APP_HTTP -e APP_DIR -e admin@local.gg`. The checklist above covers everything the template ships with.

---

## Quick Start (Docker)

Multi-arch images (`linux/amd64`, `linux/arm64`) are published to GitHub Container Registry.

Create a `compose.yaml` (or use [docker-compose-prod.yml](docker-compose-prod.yml) from this repo):

```yaml
services:
  app:
    image: ghcr.io/owner/app:latest
    container_name: app
    ports:
      - "8090:8090"
    volumes:
      - ./pb_data:/app/pb_data
    restart: unless-stopped
```

Start it:

```bash
docker compose up -d
```

Open **http://localhost:8090** for the app and **http://localhost:8090/_/** for the admin UI.

> [!NOTE]
> **Bind-mount ownership:** The Alpine image runs as `root` by default, which creates root-owned files in `./pb_data`. Set `user: "${UID}:${GID}"` on the service or use a named Docker volume if you prefer non-root ownership.

<details>
<summary>Other Docker build options (from source / prebuilt binary)</summary>

**Build from source** (works from a fresh clone, no local Go/Bun toolchain required):

```bash
docker compose up -d --build
```

**Package a locally built release binary:**

```bash
mise run build:release
docker build -f server/Dockerfile --target release -t app server/bin
```

</details>

---

## Quick Start (Binary & Systemd)

Download the archive for your OS/architecture from the [latest release](https://github.com/owner/app/releases/latest):

```bash
tar -xzf app_<version>_<os>_<arch>.tar.gz
sudo install -m 755 app /usr/local/bin/app
```

Run it directly:

```bash
app serve
```

### Running as a systemd service

Create a dedicated user and data directory:

```bash
sudo useradd --system --no-create-home app
sudo mkdir -p /var/lib/app
sudo chown app:app /var/lib/app
```

Create `/etc/systemd/system/app.service`:

```ini
[Unit]
Description=App
After=network.target

[Service]
User=app
Group=app
ExecStart=/usr/local/bin/app serve
Environment=APP_DIR=/var/lib/app
Environment=APP_HTTP=0.0.0.0:8090
Restart=on-failure

[Install]
WantedBy=multi-user.target
```

Enable and start:

```bash
sudo systemctl daemon-reload
sudo systemctl enable --now app
```

> [!IMPORTANT]
> `APP_DIR` is **required** in systemd units. Without it, the default data directory is resolved relative to the binary's absolute path (`/usr/local/bin/pb_data`), which will fail for an unprivileged service user.

---

## First Login

On first startup, the template seeds a default superuser account:

- **URL:** `http://localhost:8090/_/` (Admin UI) / `http://localhost:8090` (Web App)
- **Email:** `admin@local.gg`
- **Password:** `admin123`

> [!WARNING]
> **Change the default password immediately** if your instance is reachable outside localhost. You can update it from the Admin UI or via CLI:
>
> ```bash
> app superuser upsert admin@local.gg 'your-strong-password'
> ```

---

## Configuration

No config file is required. Everything is configured through CLI flags and environment variables.

**Precedence:** `CLI flag > environment variable > default` (empty values are treated as unset).

| Variable | CLI Flag | Description | Default (Binary) | Default (Docker) |
| --- | --- | --- | --- | --- |
| `APP_HTTP` | `--http` | TCP address to listen on (`0.0.0.0:8090`, `:8090`, ...) | `127.0.0.1:8090` | `0.0.0.0:8090` |
| `APP_DIR` | `--dir` | Path to the `pb_data` directory | `pb_data` (next to the binary) | `/app/pb_data` |
| `PORT` | *(none)* | fallback maps to `:<PORT>` when `APP_HTTP` is unset | *(none)* | *(none)* |

> [!TIP]
> The Docker image sets defaults via `ENV` (not `CMD` flags), so overriding `APP_HTTP` or `APP_DIR` in your Compose `environment:` block works as expected.

---

## Reverse Proxy & TLS

Everything (web UI, API, realtime SSE, media files, and the admin UI) is served on port **8090**. Point a single virtual host at it with no path rewriting.

**Example with Caddy:**

```caddyfile
app.example.com {
    reverse_proxy 127.0.0.1:8090
}
```

**Built-in automatic TLS (no reverse proxy):**

PocketBase can also manage Let's Encrypt certificates directly when running the binary on ports 80/443:

```bash
app serve app.example.com
```

---

## Backups & Upgrading

### Backups

All state (SQLite database, uploaded files, settings) lives in `pb_data`.

- **CLI:** `app backup create [name]` creates a backup zip in `<APP_DIR>/backups` (honors S3 settings configured in the admin UI).
- **Admin UI:** Configure automated/scheduled backups and S3 storage under **Settings -> Backups**.
- **Manual:** Copy `pb_data` while stopped (e.g. `cp -a pb_data pb_data.bak`).

> [!NOTE]
> Backups are **restored from the Admin UI only** (`Settings -> Backups`).

### Upgrading

Always back up `pb_data` before upgrading. Schema migrations run automatically on startup.

**Docker:**

```bash
cp -a pb_data pb_data.bak
docker compose pull
docker compose up -d
```

**Binary:**

```bash
cp -a /var/lib/app /var/lib/app.bak
# Replace /usr/local/bin/app with the new release binary, then:
sudo systemctl restart app
```

---

## CLI Reference

| Command | Description |
| --- | --- |
| `app serve` | Start the server (`--http`, `--dir`, `--origins`, or `serve <domain>` for auto-TLS) |
| `app superuser upsert <email> <pass>` | Create or update an admin account (also `create`, `update`, `delete`, `otp`, `ips`) |
| `app backup create [name]` | Create a backup archive (local or S3, matching admin UI settings) |
| `app backup list` | List local backup archives |
| `app migrate` | Manage schema migrations (`up`, `down`, `create`, `collections`, `history-sync`) |
| `app info` | Print versions and effective configuration (useful for bug reports) |
| `app help [command]` | Show CLI help |
| `app --version` | Print the app and embedded PocketBase versions |

---

## Development

### Prerequisites

Toolchain versions (Go, Bun, `golangci-lint`, `goreleaser`, `lefthook`) are pinned in [mise.toml](mise.toml) and managed with [mise](https://mise.jdx.dev):

```bash
mise install
mise run install                    # Installs client dependencies and git hooks
cp client/.env.example client/.env  # PB_TYPEGEN_* creds used by type generation
mise run dev                        # Starts Vite dev server (:3000) + Go server (:8090)
mise run dbgen                      # Generates client/src/typings/pocketbase.ts
```

### Common Tasks

```bash
mise run dev              # Vite dev server (:3000) + Go server (:8090)
mise run db:generate      # Promote the dev DB schema into server/migrations/
mise run dbgen            # Regenerate PocketBase TypeScript types
mise run build:release    # Build client + embed SPA + static binary -> server/bin/app
mise run release:snapshot # Offline GoReleaser dress rehearsal (publishes nothing)
mise run lint             # tsc + ESLint + prettier --check (client), go vet + golangci-lint (server)
mise run format           # prettier --write (client) + gofmt -w (server)
mise run test             # bun test (client) + go test ./... (server)
cd client && bun run add-component <name>  # Add a Shadcn-UI component to src/ui/
```

See [AGENTS.md](AGENTS.md) and [client/AGENTS.md](client/AGENTS.md) for architecture details, database migration workflows, and code conventions.

---

## License

Licensed under the [MIT License](LICENSE).
