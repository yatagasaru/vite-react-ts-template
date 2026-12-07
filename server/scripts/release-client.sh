#!/bin/sh
# Client prep shared by the release pipeline and the local snapshot: builds the
# production SPA into server/pb_public for goreleaser to embed. No Go compile
# and no placeholder restore: the snapshot task restores it after goreleaser.
set -e

# land in the repo root regardless of caller CWD
cd "$(dirname "$0")/../.."

if [ ! -d client/node_modules ]; then
	echo "release-client: client/node_modules missing - run mise run install:client first" >&2
	exit 1
fi

# fresh clones lack the gitignored generated types; they are type-only imports,
# so a dummy stub satisfies the build
if [ ! -f client/src/typings/pocketbase.ts ]; then
	mkdir -p client/src/typings
	printf '// Dummy types for release/Docker build\nexport interface Collections {}\nexport type TypedPocketBase = unknown;\n' > client/src/typings/pocketbase.ts
	echo "release-client: wrote dummy stub for missing client/src/typings/pocketbase.ts"
fi

echo "release-client: building client with production env (VITE_PB_URL=/)"
# bun goes through mise x for the pinned toolchain
(cd client && VITE_PB_URL=/ mise x -- bun run build)

echo "release-client: copying client build into server/pb_public (embedded at compile)"
rm -rf server/pb_public
cp -r client/build server/pb_public
[ -f server/pb_public/index.html ] || {
	echo "release-client: client build produced no index.html" >&2
	exit 1
}

echo "release-client: done - server/pb_public holds the production SPA"
