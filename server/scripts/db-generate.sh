#!/bin/sh
# Promote the dev DB schema into a single snapshot migration in server/migrations/.
# Expects the workflow documented in AGENTS.md "Go migrations": schema edits
# happen in the admin UI against the dev DB live (automigrate is off); this is
# the only path from dev DB to a committed migration.
set -e

# land in server/ regardless of caller CWD
cd "$(dirname "$0")/.."

# transcripts of the sub-commands' output; removed on every exit
tmp=$(mktemp)
tmp_edit=$(mktemp)
trap 'rm -f "$tmp" "$tmp_edit"' EXIT

# start from an empty scratch dir so only this run's snapshot gets promoted
find dev_migrations -type f ! -name ".gitkeep" -delete

echo "db:generate: snapshotting dev DB schema"
# capture combined stdout+stderr: PB always prints the y/N prompt, its SQL
# debug lines and "Successfully created file ..." even when the snapshot is
# later discarded as redundant. Replay it only when the command fails.
if ! printf "y\n" | go run . migrate collections --dir=pb_data >"$tmp" 2>&1; then
	cat "$tmp" >&2
	echo "db:generate: snapshotting the dev DB schema failed - see the output above" >&2
	exit 1
fi

snapshot=$(find dev_migrations -type f -name "*_collections_snapshot.go" -print -quit)
if [ -z "$snapshot" ]; then
	echo "db:generate: no snapshot file was generated - nothing to promote (snapshot cancelled or failed)" >&2
	cat "$tmp" >&2
	exit 1
fi

# no-op guard: a semantically identical snapshot would only add a redundant
# migration. diffsnapshot exits 0 identical, 1 differ, 2 error. It is built to
# bin/ and executed directly because `go run` collapses every non-zero child
# exit to its own 1, hiding the error exit from the check below.
latest=$(find migrations -name "*_collections_snapshot.go" | sort | tail -n 1)
if [ -n "$latest" ]; then
	go build -o bin/diffsnapshot ./cmd/diffsnapshot
	set +e
	bin/diffsnapshot "$snapshot" "$latest" >"$tmp" 2>&1
	cmp_status=$?
	set -e
	if [ "$cmp_status" -eq 0 ]; then
		rm -f "$snapshot"
		echo "db:generate: no schema changes since migrations/$(basename "$latest") - nothing to promote"
		exit 0
	fi
	if [ "$cmp_status" -ne 1 ]; then
		cat "$tmp" >&2
		echo "db:generate: diffsnapshot failed comparing $snapshot with $latest (exit $cmp_status)" >&2
		exit 1
	fi
	# exit 1: the schemas differ; surface the captured diff hint and promote
	cat "$tmp"
fi

promoted="migrations/$(basename "$snapshot")"
# two promotes within the same unix second would produce the same filename
# and silently overwrite the earlier snapshot
if [ -e "$promoted" ]; then
	echo "db:generate: $promoted already exists - refusing to overwrite (promoted twice in the same second?)" >&2
	exit 1
fi
mv "$snapshot" migrations/

# flip deleteMissing: PB generates snapshots with false (import keeps
# collections/fields absent from the JSON), but the dev DB is the source of
# truth, so dev deletions must reach existing databases.
grep -q 'app\.ImportCollectionsByMarshaledJSON(\[\]byte(jsonData), false)' "$promoted" || {
	echo "db:generate: unexpected ImportCollectionsByMarshaledJSON call in $promoted - update deleteMissing manually" >&2
	exit 1
}
sed "s/app.ImportCollectionsByMarshaledJSON(\[\]byte(jsonData), false)/app.ImportCollectionsByMarshaledJSON([]byte(jsonData), true)/" "$promoted" >"$tmp_edit" && cat "$tmp_edit" >"$promoted"

# the snapshot declares its scratch package (dev_migrations); promoted
# migrations live in package migrations. Fail loudly instead of mangling the
# file if the generated header ever changes shape.
head -n 1 "$promoted" | grep -q "^package dev_migrations$" || {
	echo "db:generate: unexpected first line in $promoted - fix the package declaration manually" >&2
	exit 1
}
sed "1s/^package dev_migrations$/package migrations/" "$promoted" >"$tmp_edit" && cat "$tmp_edit" >"$promoted"

# history-sync must run after the scratch is cleared and the snapshot moved:
# it drops _migrations rows whose files are no longer registered by the binary
find dev_migrations -type f ! -name ".gitkeep" -delete
go run . migrate history-sync --dir=pb_data

echo "db:generate: snapshot promoted into server/migrations - commit it, then run mise run dbgen"
