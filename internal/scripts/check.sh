#!/usr/bin/env bash
set -Eeuo pipefail
cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../.."
export GOWORK=off
export GOFLAGS="${GOFLAGS:-} -mod=readonly -buildvcs=false"
mode="${1:-all}"
[[ $# -le 1 ]] || exit 2
reports="$PWD/internal/reports/tests"
mkdir -p "$reports"
fmt() {
    local output
    output="$(gofmt -l main.go ./*_test.go controller grid migrations models router security services tests internal/tooling/testreport internal/tooling/healthcheck)"
    [[ -z "$output" ]] || { printf 'Run gofmt on:\n%s\n' "$output" >&2; return 1; }
}
run_tests() {
    local label="$1"; shift
    local status=0 summary=0
    go test -json "$@" ./... -count=1 > "$reports/$label.jsonl" 2>&1 || status=$?
    go run ./internal/tooling/testreport "$reports/$label.jsonl" "$reports/$label.xml" "$label" || summary=$?
    if (( status != 0 || summary != 0 )); then
        tail -n 40 "$reports/$label.jsonl" >&2
        return 1
    fi
}
case "$mode" in
    fmt) fmt ;;
    vet) go vet ./... ;;
    test) run_tests unit ;;
    race) run_tests race -race ;;
    integration)
        # The fixture enforces the restricted-agent policy before Docker access.
        go vet -tags=integration ./...
        run_tests integration -race -tags=integration -timeout=10m ;;
    build) go build -o internal/reports/gomnium-skeleton . ;;
    generated)
        go run models/generate.go -check
        go run migrations/generate.go -check ;;
    coverage)
        # Reuse the framework's generated-header and test-helper coverage policy.
        policy_source="${GOMNIUM_FRAMEWORK_DIR:-../gomnium}/internal/tooling/coverage/main.go"
        [[ -f "$policy_source" ]] || { echo 'Framework coverage policy unavailable' >&2; exit 1; }
        out="$PWD/internal/reports/coverage"
        mkdir -p "$out/raw"
        policy="$(mktemp "${TMPDIR:-/tmp}/skeleton-coverage.XXXXXX")"
        trap 'rm -f -- "$policy"' EXIT
        go build -o "$policy" "$policy_source"
        go list -json ./... > "$out/raw/packages.json"
        "$policy" packages "$out/raw/packages.json" --root "$PWD" --sources-output "$out/raw/sources.json" > "$out/packages.txt"
        packages="$(paste -sd, "$out/packages.txt")"
        [[ -n "$packages" ]] || { echo 'No production packages to instrument' >&2; exit 1; }
        if ! go test ./... -count=1 -timeout=10m -covermode=atomic -coverpkg="$packages" -coverprofile="$out/raw/unit.cover" > "$out/unit.log" 2>&1; then
            tail -n 40 "$out/unit.log" >&2; exit 1
        fi
        "$policy" "$out/raw/unit.cover" --sources-file "$out/raw/sources.json" --packages-file "$out/packages.txt" --output "$out/unit.cover" > "$out/summary.md"
        cat "$out/summary.md"
        go tool cover -func="$out/unit.cover" > "$out/functions.txt"
        tail -n 1 "$out/functions.txt"
        go tool cover -html="$out/unit.cover" -o "$out/unit.html" ;;
    all)
        for check in fmt vet test race generated build; do
            printf '\nChecking %s\n' "$check"
            bash internal/scripts/check.sh "$check"
        done
        make test-tools ;;
    *) echo 'Usage: check.sh {fmt|vet|test|race|integration|build|generated|coverage|all}' >&2; exit 2 ;;
esac
