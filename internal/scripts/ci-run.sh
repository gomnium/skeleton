#!/usr/bin/env bash
# Capture full diagnostics without flooding GitLab's job log.
set -Eeuo pipefail
label="$1"; shift
[[ "$label" =~ ^[a-zA-Z0-9_-]+$ && $# -gt 0 ]] || exit 2
mkdir -p internal/reports/ci
log="internal/reports/ci/$label.log"
status=0
"$@" > "$log" 2>&1 || status=$?
lines=20
(( status == 0 )) || lines=80
tail -n "$lines" "$log" | awk '{sub(/ of statements in .*/, " of statements [instrumentation list in artifact]")} length($0)>800 {print substr($0,1,800) " ... [see full artifact]"; next} {print}'
printf 'Full log: %s\n' "$log"
exit "$status"
