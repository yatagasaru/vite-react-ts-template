#!/bin/sh
# Offline release dress rehearsal: prep the SPA, run a goreleaser snapshot,
# then restore the pb_public placeholder on exit. The restore must come after
# goreleaser, because go:embed snapshots the directory at compile time.
set -e

# land in the repo root regardless of caller CWD
cd "$(dirname "$0")/../.."

# release-client.sh wipes pb_public below: refuse rather than silently
# discarding uncommitted user edits via the checkout at the end
if ! git diff --quiet -- server/pb_public/index.html; then
	echo "release:snapshot: server/pb_public/index.html has uncommitted changes - commit or stash them first (the snapshot overwrites and restores it)" >&2
	exit 1
fi
# runs on every exit, failed goreleaser runs included: leftover assets/ would
# be embedded by the next go run/build alongside the placeholder
trap 'rm -rf server/pb_public && git checkout -- server/pb_public/index.html' EXIT

sh server/scripts/release-client.sh
mise x -- goreleaser release --snapshot --clean

echo "release:snapshot: done - artifacts in dist/, placeholder restored"
