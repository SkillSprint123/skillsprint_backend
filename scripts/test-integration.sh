#!/usr/bin/env bash
set -euo pipefail

# Use PostgreSQL binaries from PATH, or set PG_BIN to their directory.
pg_bin_dir="${PG_BIN:-$(pg_config --bindir)}"
for binary in initdb pg_ctl; do
  if [[ ! -x "$pg_bin_dir/$binary" ]]; then
    echo "PostgreSQL binary not found: $pg_bin_dir/$binary" >&2
    exit 1
  fi
done

project_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
# A short private path also avoids macOS Unix socket path-length limits.
pg_test_root="$(mktemp -d /tmp/skillsprint-pg.XXXXXX)"
pg_data_dir="$pg_test_root/data"

cleanup() {
  if [[ -f "$pg_data_dir/postmaster.pid" ]]; then
    if ! "$pg_bin_dir/pg_ctl" -D "$pg_data_dir" -m fast -w stop > /dev/null 2>&1; then
      echo "Could not stop test PostgreSQL; preserved files at $pg_test_root" >&2
      return 1
    fi
  fi
  rm -rf "$pg_test_root"
}
trap cleanup EXIT

if ! "$pg_bin_dir/initdb" -D "$pg_data_dir" --username=skillsprint_test \
  --auth-local=trust --auth-host=reject --no-locale --encoding=UTF8 --no-sync \
  > "$pg_test_root/initdb.log" 2>&1; then
  cat "$pg_test_root/initdb.log" >&2
  exit 1
fi

# Unix socket only: no TCP listener and no changes to the Homebrew service.
if ! "$pg_bin_dir/pg_ctl" -D "$pg_data_dir" -l "$pg_test_root/server.log" \
  -o "-h '' -k $pg_test_root -p 55432 -c shared_buffers=16MB -c max_connections=20" \
  -w start; then
  cat "$pg_test_root/server.log" >&2
  exit 1
fi

export TEST_DATABASE_URL="host=$pg_test_root port=55432 user=skillsprint_test dbname=postgres sslmode=disable connect_timeout=5"
cd "$project_dir"
go test ./... -count=1 -v "$@"
