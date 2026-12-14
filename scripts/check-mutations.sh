#!/usr/bin/env bash
#
# Mutation gate: no mutant of a changed line may survive.
#
# A full run mutates the whole module and takes hours, so the gate is scoped to
# the diff against a base. The base is the first of:
#
#   * $MUTATION_BASE, for a CI job that knows what the change is compared to;
#   * origin/master, for a working copy that has it;
#
# and with neither, the whole module is mutated.
#
# Gathering coverage runs the test suite, so TEST_POSTGRES_URL has to point at
# a live instance here as well:
#
#   docker compose up -d postgres_test
#   export TEST_POSTGRES_URL=postgres://minhareceita:minhareceita@localhost:5555/minhareceita?sslmode=disable
#
set -euo pipefail

cd "$(dirname "$0")/.."

if [ -z "${TEST_POSTGRES_URL:-}" ]; then
    echo "TEST_POSTGRES_URL is not set: gathering coverage would fail." >&2
    exit 1
fi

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
# Gremlins walks the tree itself, so it has to be told about .cache/, where the
# CI keeps the Go module and build caches: without this it scans every file of
# every dependency.
gremlins unleash ${base:+--diff "$base"} \
    --exclude-files '\.cache/' \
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
