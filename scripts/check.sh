#!/usr/bin/env bash
#
# Runs every check the project asks of a change: formatting, vet, the test
# suite with the race detector, and mutation testing over what changed.
#
# The mutation gate is scoped to the diff against a base, because a full run
# mutates the whole module and takes hours. The base is the first of:
#
#   * $MUTATION_BASE, for a CI job that knows what the change is compared to;
#   * origin/master, for a working copy that has it;
#
# and with neither, the whole module is mutated.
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
unformatted="$(gofmt -s -l .)"
if [ -n "$unformatted" ]; then
    echo "$unformatted" >&2
    echo "Run gofmt -s -w on the files above." >&2
    exit 1
fi

echo "==> go vet"
go vet ./...

echo "==> go test --race"
go test --race ./...

if ! command -v gremlins > /dev/null; then
    echo "gremlins is not installed: go install github.com/go-gremlins/gremlins/cmd/gremlins@latest" >&2
    exit 1
fi

base="${MUTATION_BASE:-}"
if [ -z "$base" ] && git rev-parse --verify --quiet origin/master > /dev/null; then
    base="origin/master"
fi

echo "==> gremlins${base:+ (diff against $base)}"
set +e
gremlins unleash ${base:+--diff "$base"} \
    --test-selection \
    --threshold-efficacy 100 \
    --fail-on timed-out,errored,flaky \
    --output-statuses lnv \
    ./...
status=$?
set -e

# 20 is "the diff changed Go files, but none of them is a file the run walked",
# which is what a change to the docs or to the CI looks like from here.
if [ "$status" -eq 20 ]; then
    echo "No mutable change in the diff."
    exit 0
fi
exit "$status"
