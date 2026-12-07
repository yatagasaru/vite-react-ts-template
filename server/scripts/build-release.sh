#!/bin/sh
# Build the self-contained release binary: client SPA embedded + static Go build.
# The generated pb_public/ is wiped and the tracked index.html placeholder
# restored on exit, because go:embed snapshots the directory at build time.
set -e

# land in server/ regardless of caller CWD
cd "$(dirname "$0")/.."

# captured before pb_public is overwritten: a dirty index.html at compile time
# would stamp -dirty onto every release build
version=$(git describe --tags --always --dirty)

if [ ! -d ../client/node_modules ]; then
	echo "build:release: client/node_modules missing - run mise run install:client first" >&2
	exit 1
fi

# fresh clones lack the gitignored generated types; they are type-only imports,
# so a dummy stub satisfies the build
if [ ! -f ../client/src/typings/pocketbase.ts ]; then
	mkdir -p ../client/src/typings
	printf '// Dummy types for release/Docker build\nexport interface Collections {}\nexport type TypedPocketBase = unknown;\n' > ../client/src/typings/pocketbase.ts
	echo "build:release: wrote dummy stub for missing client/src/typings/pocketbase.ts"
fi

echo "build:release: building client with production env (VITE_PB_URL=/)"
# VITE_PB_URL only; client/.env holds the user's PB_TYPEGEN_* creds and is
# never touched. bun goes through mise x for the pinned toolchain.
(cd ../client && VITE_PB_URL=/ mise x -- bun run build)

echo "build:release: copying client build into server/pb_public (embedded at compile)"
# the build overwrites and later restores the placeholder: refuse rather than
# silently discarding uncommitted user edits via the restore trap below
if ! git diff --quiet -- pb_public/index.html; then
	echo "build:release: pb_public/index.html has uncommitted changes - commit or stash them first (the build overwrites and restores it)" >&2
	exit 1
fi
# runs on every exit, failed compiles included: leftover assets/ would be
# embedded by the next go run/build alongside the placeholder
trap 'rm -rf pb_public && git checkout -- pb_public/index.html' EXIT
rm -rf pb_public
cp -r ../client/build pb_public
[ -f pb_public/index.html ] || {
	echo "build:release: client build produced no index.html - refusing to compile" >&2
	exit 1
}

echo "build:release: compiling server (version: $version)"
CGO_ENABLED=0 go build -ldflags "-s -w -X main.version=$version" -o bin/app .

# pb_public is restored by the EXIT trap once the embed has been snapshotted
echo "build:release: done - server/bin/app (version $version)"
