# AGENTS.md

This file provides guidance to AI coding agents when working with code in this repository.

**Scope:** this file covers the monorepo, the Go server, and cross-cutting workflows. Client-side conventions - `src/` layout, naming, components, hooks, state, TypeScript, styling, testing - live in [`client/AGENTS.md`](client/AGENTS.md). Keep one copy of each rule: this file links there instead of restating client guidance, and vice versa.

## Project Overview

This repository is a full-stack web application template that ships as a single static Go binary. The binary embeds PocketBase (API, realtime, files, admin UI) and the compiled React SPA, so one process serves the whole application with no external database or static file server.

**Tech Stack:** Go 1.27 + PocketBase v0.42.3 embedded as a framework (server), React 19 + TypeScript 5.8 + Vite 7 (client), TailwindCSS 4 + Shadcn-UI + Jotai + React Query.

**Monorepo Structure (mise-orchestrated standalone bun package):**

- `client/` - React web application
- `server/` - Go module: the single deployable binary embedding PocketBase (API, admin UI, SPA hosting)

The root is orchestrated by `mise.toml` (toolchain pins + tasks). `client/` is the sole bun package, with its own lockfile and `node_modules`; `server/` is the Go module `app/server`.

## Core Philosophy

The codebase follows a **feature-scoped** and **co-located** development model:

- **Feature-Scoped:** Code related to a specific feature (e.g., `Auth`, `pages/home`) is grouped together.
- **Co-location:** Everything a feature needs - logic, types, and sub-components - lives in the same directory.
- **Clear Separation:** Global/shared code and feature-local code are kept strictly apart (see [`client/AGENTS.md`](client/AGENTS.md) for the client-side layout).
- **Single Data Source:** All code involving data models, API calls, or queries is strictly derived from the PocketBase schema and generated types. Never infer or assume data structures (see [Database Schema](#database-schema)).

## Common Commands

All tasks are defined in the root `mise.toml` - run them from anywhere in the repo:

```bash
mise run install       # Fresh-clone bootstrap: installs client/ deps and runs lefthook install
mise run dev           # Start client (vite, port 3000) + Go server (PocketBase, port 8090)
mise run dev:client    # Start only client (port 3000)
mise run dev:db        # Build server/bin/app and serve it on port 8090
mise run db:generate   # Promote the dev DB schema into a migration in server/migrations/

mise run build         # Build the client SPA into client/build
mise run build:release # Self-contained release binary -> server/bin/app (SPA embedded, placeholder restored)

mise run release:snapshot # Release pipeline dress rehearsal: builds all artifacts + images offline, publishes nothing

mise run dbgen         # Generate PocketBase TypeScript types into client/src/typings/pocketbase.ts (run after schema changes; needs the dev server running + PB_TYPEGEN_* env)

mise run lint          # Lint both: tsc + ESLint + prettier --check (client), gofmt check + go vet + golangci-lint (server)
mise run format        # prettier --write (client) + gofmt -w (server)
mise run format:check  # prettier --check (client) + gofmt -l (server)
mise run type-check    # TypeScript type checking (client)
mise run test          # Run client tests (bun) and server tests (go test ./...)
```

Two setup notes:

- Beyond `mise run install`, type-check and `lint:client` additionally require `mise run dbgen` to have run once (the server half, `lint:server`, has no such requirement) - the generated types (`client/src/typings/pocketbase.ts`) are gitignored, and dbgen needs a running dev server + `PB_TYPEGEN_*` env.
- mise must be activated in the shell (`eval "$(mise activate bash)"`, or shims) so the pre-commit hook's `gofmt`/`golangci-lint`/`bunx` resolve on plain `git commit`.

Per-folder commands (bun lives strictly inside `client/`):

```bash
# From client/ (bun is the package manager + runtime)
cd client && bun install / bun run dev / bun run build / bun run lint / bun run type-check / bun run test / bun run dbgen

# Server (Go, run from server/; requires go 1.27+)
go build ./...         # Compile the server module
go vet ./...           # Static analysis of the server module
golangci-lint run      # Full Go lint (errcheck, staticcheck, ...) - same as mise run lint:server
go test ./...          # Run Go tests
```

**Important:** `bun` is the package manager and runtime for `client/` only. The repo root has no package.json - it is orchestrated by mise (`mise.toml` holds the toolchain pins and the tasks above). Use mise tasks for cross-package workflows, `bun` for everything inside `client/` (`install`, `add`, `remove`, `run`). Never use `npm` or `yarn`. The `server/` module is outside bun's reach - it is managed by `go` (`go get`, `go mod tidy`).

## High-Level Architecture

### Data Flow

```text
User Interaction -> React UI -> React Query Hook -> PocketBase API
                        |                              |
                        v                              v
                   Jotai State                     Database
```

Client-side patterns (state management, API hooks, components, styling) are documented in [`client/AGENTS.md`](client/AGENTS.md).

### Database Schema

The single source of truth for data models is the PocketBase schema:

- **Committed:** Go migrations in `server/migrations/`. Schema changes are made in the admin UI against the running dev server (they apply to the dev DB live; no files are generated - automigrate is off), then promoted with `mise run db:generate`, which snapshots the dev DB into a single migration file in `server/migrations/` -> commit it. `mise run dbgen` still refreshes the generated types afterward.
- **Generated (gitignored, local only):** `client/src/typings/pocketbase.ts`, produced by `mise run dbgen` (it talks to the running server's HTTP API).

Always reference the schema and generated types when creating data-related features.

## Server Architecture

The backend is a single Go binary (`server/`) that embeds PocketBase v0.42.3 as a framework (`ganigeorgiev.com/pocketbase/pocketbase`, pinned in `server/go.mod`). One process serves the DB, API, realtime, files, admin UI, and the built SPA (embedded at compile time via `go:embed`, with a disk `./pb_public` dir preferred at runtime; index.html fallback for client routes, unknown `/api/*` paths get PocketBase's JSON 404).

```text
server/
|-- main.go              # bootstrap: env layer, migratecmd registration, custom routes, SPA route (disk > embedded)
|-- migrations/
|   `-- 1700000000_initial_superuser.go   # seeds admin@local.gg / admin123
|-- dev_migrations/      # gitignored scratch dir for `migrate collections` snapshots
|-- pb_public/
|   `-- index.html       # tracked placeholder; release builds copy the real SPA in, then restore the placeholder
|-- cmd/
|   `-- diffsnapshot/    # semantic snapshot comparator used by db:generate's no-op guard (+ test)
|-- internal/
|   |-- cmds/            # app commands: help, info, backup create/list, version composition (+ tests)
|   `-- envcfg/          # APP_HTTP / APP_DIR / PORT resolution, flag > env > default (+ tests)
|-- scripts/
|   |-- build-release.sh    # mise run build:release (client build -> embed -> compile -> restore placeholder, in that order)
|   |-- db-generate.sh      # mise run db:generate (snapshot the dev DB, promote into migrations/, history-sync)
|   |-- release-client.sh   # shared client-prep recipe for release.yml + release:snapshot (refuses without client/node_modules)
|   `-- release-snapshot.sh # mise run release:snapshot (goreleaser --snapshot: builds everything, publishes nothing, restores the tree)
|-- go.mod / go.sum
`-- Dockerfile           # 3-exit BuildKit image: source, release, release-goreleaser
```

### Embedded SPA (`pb_public`)

`main.go` declares `//go:embed all:pb_public`, so the dir must exist at compile time - a tracked placeholder `index.html` is committed and `server/.gitignore` ignores everything else under `pb_public/`. At request time a `./pb_public` dir on disk wins over the embedded FS (the Docker image ships no `pb_public` dir, so it serves the embedded FS - unless one is mounted at `/app/pb_public`). `mise run build:release` (`server/scripts/build-release.sh`) builds the client with production env inline (no `client/.env` mutation; missing gitignored types get the Dockerfile's dummy stub), wipes and copies the output into `pb_public/`, compiles with `CGO_ENABLED=0` and the version ldflags, then restores the tracked placeholder - that restore must come **after** the compile, since embed snapshots the disk at build time. The restore is an `EXIT` trap, so it also runs when the compile fails; a dirty `pb_public/index.html` aborts the build up front instead of being silently discarded.

### Environment layer (`internal/envcfg/`)

`APP_HTTP` (full TCP address), `APP_DIR` (data dir), and `PORT` (PaaS fallback -> `:<PORT>` when `APP_HTTP` is unset); precedence flag > env > default, empty = unset. The two flags inject at different points: `APP_DIR` before app construction via `pocketbase.NewWithConfig(Config{DefaultDataDir})` (the app captures the data dir eagerly), `APP_HTTP` seeds the serve command's flag pre-`Execute()`. Unit tests cover the precedence table.

### Version stamping

`main.version` is the ldflags target (`build:release` stamps `git describe --tags --always --dirty`, captured before `pb_public` is overwritten so the placeholder dirt never stamps `-dirty`). `--version` composes it with the PocketBase module version read from `debug.ReadBuildInfo` (`internal/cmds/version.go`); unstamped builds fall back to the VCS revision.

### app commands (`internal/cmds/`)

Beyond PB's serve/superuser/migrate, `main.go` registers `help` (replaces PB's hidden help stub), `info` (versions + effective config for support reports), and `backup create/list` over `core.App` backup APIs. Backup restore is admin-UI-only: `RestoreBackup` ends in an execve restart of the current process, which as a CLI command would re-run itself forever.

### Go migrations (`migrations/`)

Migrations are native Go code in `server/migrations/`, compiled into the binary (pulled in via a blank import in `main.go`). The template starts with a single migration, `1700000000_initial_superuser.go`, which seeds the default superuser `admin@local.gg` / `admin123`. On boot (`serve`) the runner auto-applies any not-yet-applied registered migrations before the API starts - that is how promoted migrations reach deployments. `main.go` also registers the migratecmd plugin (Go templates) purely for its `migrate` subcommands - automigrate is off - with the CWD-relative `Dir` pointed at `server/dev_migrations/`, a gitignored scratch dir (`mise run dev:db` runs with `server/` as CWD, so that Dir resolves there).

The schema-iteration workflow: edit collections in the admin UI while the dev server runs (the dev DB changes live, no files are generated), then run `mise run db:generate` when the state is worth promoting. The task snapshots the dev DB (`go run . migrate collections --dir=pb_data`, prompt answered via piped stdin) into `dev_migrations/`, moves the generated file into `migrations/`, clears the scratch dir, and finishes with `go run . migrate history-sync --dir=pb_data`. That ordering is load-bearing: history-sync must run after the scratch dir is cleared and the snapshot moved, because the `go run .` binary registers whatever migration files are compiled into it and history-sync deletes `_migrations` rows whose files are no longer registered. Snapshotting and history-sync are safe while the dev server is running (SQLite WAL + busy_timeout allow concurrent readers and a short writer). The promoted migration registers only after a rebuild + restart (`mise run dev:db` rebuilds on start); the schema change itself is already applied to the dev DB. Before promoting, the fresh snapshot is compared against the newest `migrations/*_collections_snapshot.go` with `server/cmd/diffsnapshot`: when they are semantically identical the promote aborts as a clean no-op (exit 0, scratch deleted, nothing to commit), with serializer-era drift like empty `help` keys, `null` vs `[]` and `""` vs omitted values normalized away. `mise run dbgen` remains a separate step afterwards (needs the running server + `PB_TYPEGEN_*` env).

The promote task rewrites the generated snapshot in two ways: the package declaration (`dev_migrations` -> `migrations`, so the file compiles in the target package) and the import flag (`ImportCollectionsByMarshaledJSON(..., true)`). PB generates snapshots with `deleteMissing=false`, which *keeps* collections and fields that are absent from the JSON - that would silently swallow deletions made in dev, since the dev DB is the source of truth. With `true`, anything missing from the snapshot is deleted on existing databases; a fresh replay still converges correctly because the newest snapshot runs last. Consequence: collections or fields created only in a deployment's admin UI (out-of-band, not via a promoted snapshot) would be wiped by the next promote - don't do that; all schema changes belong in dev. Promoted snapshots accumulate in `migrations/`; when one is fully superseded by a newer snapshot, delete the old file and run `go run . migrate history-sync` (from `server/`) so its `_migrations` row disappears too.

### PocketBase version pinning and upstream

PocketBase is pre-1.0: its Go API churns between minors, so upgrades are deliberate `go.mod` bumps in `server/` followed by re-verification of every touched API - never silent drift. PocketBase moved off GitHub in Oct 2026: the GitHub repo is archived (v0.40.6 was its last release), source lives at `ganigeorgiev.com/git/pocketbase/pocketbase`, releases are listed at `ganigeorgiev.com/pocketbase/pocketbase/releases` (JS-rendered page), docs remain at pocketbase.io, and the Go module path is `ganigeorgiev.com/pocketbase/pocketbase`.

## Environment Variables

The example file is `client/.env.example`:
```bash
VITE_PB_URL=             # PocketBase URL (default: same origin)
PB_TYPEGEN_URL=          # PocketBase URL used by the type generator
PB_TYPEGEN_EMAIL=        # Superuser email for type generation
PB_TYPEGEN_PASSWORD=     # Superuser password for type generation
```

The typegen vars live in `client/.env` because `mise run dbgen` runs with `client/` as CWD. `VITE_PB_URL` only needs a value when the client should talk to a remote server; in dev the Vite server proxies `/api` to `127.0.0.1:8090`, and in production the SPA is same-origin with the embedded PocketBase.

## Testing

Client tests run with `bun test` from `client/` (`mise run test:client` or `mise run test`). Co-location and scope rules are in [`client/AGENTS.md`](client/AGENTS.md).

Go tests live in `server/` and run with `go test ./...` (`mise run test:server`), covering `server/cmd/diffsnapshot/`, `server/internal/cmds/`, and `server/internal/envcfg/`.

## Deployment & Release Pipeline

Docker runs the same single process. `server/Dockerfile` defines one runtime with three exits from a shared `base` stage (alpine pinned minor, ENV defaults `APP_HTTP=0.0.0.0:8090` + `APP_DIR=/app/pb_data`, wget healthcheck on `/api/health`): `release` packages a prebuilt binary (`COPY app /app/app`) for manual packaging from `server/bin`, `release-goreleaser` (`COPY $TARGETPLATFORM/app` - goreleaser's dockers_v2 builds from a temp context that nests binaries under `$TARGETPLATFORM/`) is the exit the release pipeline targets, building and pushing the published `ghcr.io/owner/app` image, and `source`, the default last stage, compiles the client and the Go binary inside Docker. Two compose files stay identical except `build:` vs `image:` (parity rule - keep them parallel): `docker-compose.yml` builds from source (`docker compose up` works from a fresh clone, no mise needed), `docker-compose-prod.yml` pulls the published image. Everything - SPA, API, realtime, files, admin UI - is served on port **8090**. The `./pb_data` bind mount holds all state. PocketBase version upgrades happen by bumping `server/go.mod` and rebuilding. Tool pins are part of the same parity surface: the Dockerfile's `oven/bun` and `golang` tags mirror `mise.toml`'s bun/go - bump them together.

- **TLS:** front the container with your own reverse proxy - one vhost to :8090, no path rewriting needed.
- **Bind-mount file ownership:** the stock alpine runtime image runs as root, so files written under `./pb_data` end up root-owned on the host. Run the container with a uid-matched user, or use a named volume, to avoid root-owned files.

### Release pipeline

Releases are tag-driven: pushing a `v*` tag runs `.github/workflows/release.yml` (checkout@tag with `fetch-depth: 0` -> `jdx/mise-action@v5` -> `docker/setup-buildx-action@v4` for the BuildKit image build + `docker/login-action@v4` for GHCR -> `mise run install:client` -> `sh server/scripts/release-client.sh` -> goreleaser `release --clean --skip=validate`); the skip is deliberate - the client build dirties the tracked `pb_public` placeholder by design (embed needs the real SPA at compile time), and checkout@tag already guarantees tag-on-HEAD, the other thing validate checks. goreleaser produces the `app_<version>_<os>_<arch>.tar.gz` archives (zip on Windows), `app_<version>_checksums.txt`, and - through the `release-goreleaser` Docker exit - the multi-arch `ghcr.io/owner/app` image (`:<tag>` + `:latest`, linux/amd64 + linux/arm64); the goreleaser-stamped version is the tag sans `v`, so archive names and `app --version` agree. `.github/workflows/ci.yml` runs on every push/PR - client tsc + ESLint with types generated in-CI against a freshly booted server, go vet + golangci-lint, `mise run test` - plus a `docker-smoke` job (master-push only) that builds the from-source image (`--target source`) and hits `/api/health`. `mise run release:snapshot` is the full offline dress rehearsal (builds all artifacts and images, publishes nothing, restores the tree). One-time manual step on first release: flip the ghcr package to public - ghcr defaults to private, so anonymous pulls fail until it is.
