#!/bin/sh
# Runs the teardown experiment normally, then with the race detector, and
# writes the tables. Needs Go 1.27.5 on PATH. Takes about 10 minutes.
set -eu
cd "$(dirname "$0")"
go version
rm -f results-normal.jsonl results-race.jsonl
TEARDOWN_RESULTS="$PWD/results-normal.jsonl" go test -count=1 -timeout 30m -run TestTeardown .
TEARDOWN_RESULTS="$PWD/results-race.jsonl" go test -race -count=1 -timeout 30m -run TestTeardown .
go run ./cmd/report results-normal.jsonl results-race.jsonl > tables.md
