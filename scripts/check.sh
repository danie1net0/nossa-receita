#!/usr/bin/env bash
#
# Runs every check the project asks of a change: formatting, vet, the linter,
# the test suite with the race detector, and the mutation gate over what
# changed (scripts/check-mutations.sh, which documents how its base is chosen).
#
# The linter has to be v2.16.0 or newer: Go 1.27's export data defeats the
# older releases (see CLAUDE.md).
#
# The tests that write to PostgreSQL need TEST_POSTGRES_URL. Without it they
# fail rather than skip, so the script says so instead of letting the run die
# halfway through:
#
#   docker compose up -d postgres_test
#   export TEST_POSTGRES_URL=postgres://minhareceita:minhareceita@localhost:5555/minhareceita?sslmode=disable
#
set -euo pipefail

cd "$(dirname "$0")/.."

if [ -z "${TEST_POSTGRES_URL:-}" ]; then
    echo "TEST_POSTGRES_URL is not set: the database tests cannot run." >&2
    exit 1
fi

echo "==> gofmt"
# Only the repository's own files: in CI the Go caches live under .cache/, and
# gofmt walks into them while the ./... patterns below skip them.
unformatted="$(git ls-files -z '*.go' | xargs -0 gofmt -s -l)"
if [ -n "$unformatted" ]; then
    echo "$unformatted" >&2
    echo "Run gofmt -s -w on the files above." >&2
    exit 1
fi

echo "==> go vet"
go vet ./...

if ! command -v golangci-lint > /dev/null; then
    echo "golangci-lint is not installed: see the lint command in CLAUDE.md" >&2
    exit 1
fi

echo "==> golangci-lint"
golangci-lint run ./...

echo "==> go test --race"
go test --race ./...

./scripts/check-mutations.sh
