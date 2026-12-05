#!/bin/bash
# Run the integration suite against a throwaway PostgreSQL 18 cluster.
set -euo pipefail
cd "$(dirname "$0")/.."
umask 077
browser=false
case "$#:${1:-}" in
  0:) ;;
  1:--browser) browser=true ;;
  *) echo 'Usage: ./dev/verify-local.sh [--browser]' >&2; exit 2 ;;
esac
if "$browser"; then
  [[ -s frontend/dist/assets/app/main.js && -d frontend/node_modules/@playwright/test ]] || {
    echo 'Run make frontend first, then install Chromium from frontend/ with npx playwright install chromium.' >&2
    exit 1
  }
fi
export GOWORK=off
if command -v brew >/dev/null; then
  export PATH="$(brew --prefix)/opt/postgresql@18/bin:$PATH"
fi
for cmd in initdb pg_ctl openssl go; do
  command -v "$cmd" >/dev/null || { echo "Missing $cmd" >&2; exit 1; }
done
[[ "$(pg_ctl --version)" == *' 18.'* ]] || { echo 'PostgreSQL 18 is required.' >&2; exit 1; }

# Ignore database, policy and login overrides from a developer shell.
for key in ${!PG@} ${!GOMNIUM_@} ${!SKELETON_@}; do
  unset "$key"
done
unset DATABASE_URL
state=$(mktemp -d /tmp/gomnium-pg.XXXXXXXX)
app_pid=''
cleanup() {
  if [[ -n "$app_pid" ]]; then
    kill -TERM "$app_pid" 2>/dev/null || true
    wait "$app_pid" 2>/dev/null || true
  fi
  if [[ -f "$state/data/postmaster.pid" ]]; then
    if ! pg_ctl -D "$state/data" -m fast -w stop; then
      echo "Stop PostgreSQL manually before removing $state" >&2
      return 1
    fi
  fi
  rm -rf -- "$state"
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM HUP

initdb -D "$state/data" -U gomnium --encoding=UTF8 --locale=C --auth-local=trust --auth-host=scram-sha-256
pg_ctl -D "$state/data" -l "$state/pg.log" \
  -o "-p 5432 -k $state -c listen_addresses='' -c unix_socket_permissions=0700" -w start || {
  cat "$state/pg.log" >&2
  exit 1
}
export GOMNIUM_TEST_POSTGRES_SOCKET="$state"
export DATABASE_URL="postgres:///postgres?host=$state&port=5432&user=gomnium&sslmode=disable"

# Run the real operator commands with isolated runtime files.
go build -o "$state/skeleton" .
mkdir "$state/config"
cp config/config.json "$state/config/"
(
  cd "$state"
  export GOMNIUM_APP__ENVIRONMENT=production
  export GOMNIUM_ORIGIN=https://app.example.test
  export GOMNIUM_BOOTSTRAP_LOGIN=verification-operator
  GOMNIUM_BOOTSTRAP_PASSWORD=$(openssl rand -hex 24)
  export GOMNIUM_BOOTSTRAP_PASSWORD
  ./skeleton migrate
  ./skeleton bootstrap
  if ./skeleton bootstrap > replay.log 2>&1; then
    echo 'Repeated operator bootstrap unexpectedly succeeded.' >&2
    exit 1
  fi
  grep -q 'policy already initialized' replay.log
)
go vet -tags=integration,localreview ./...
go test -race -tags=integration,localreview -count=1 -timeout=10m ./...

if "$browser"; then
  # Keep the seeded demo separate from the first-operator database.
  createdb -h "$state" -p 5432 -U gomnium browser_check
  export DATABASE_URL="postgres:///browser_check?host=$state&port=5432&user=gomnium&sslmode=disable"
  mkdir "$state/frontend"
  cp -R frontend/dist "$state/frontend/dist"
  port=$(node -e 'const s=require("node:net").createServer(); s.listen(0,"127.0.0.1",()=>{console.log(s.address().port); s.close()})')
  export GOMNIUM_APP__ENVIRONMENT=development GOMNIUM_SERVER__HOST=127.0.0.1 GOMNIUM_SERVER__PORT="$port"
  export GOMNIUM_ORIGIN="http://127.0.0.1:$port"
  nonce=$(openssl rand -hex 24)
  printf '%s' "$nonce" > "$state/frontend/dist/assets/verification.txt"
  admin=$(openssl rand -hex 24)
  (
    cd "$state"
    ./skeleton migrate
    GOMNIUM_DEMO_EMPLOYEE_PASSWORD=$(openssl rand -hex 24)
    GOMNIUM_DEMO_MANAGER_PASSWORD=$(openssl rand -hex 24)
    export GOMNIUM_DEMO_EMPLOYEE_PASSWORD GOMNIUM_DEMO_MANAGER_PASSWORD GOMNIUM_DEMO_ADMINISTRATOR_PASSWORD="$admin"
    ./skeleton seed
  )
  (cd "$state" && exec ./skeleton serve) >"$state/app.log" 2>&1 &
  app_pid=$!
  ready=false
  for ((attempt=0; attempt<90; attempt++)); do
    kill -0 "$app_pid" 2>/dev/null || break
    if curl -fs --max-time 3 "$GOMNIUM_ORIGIN/health/ready" >/dev/null; then ready=true; break; fi
    sleep 0.5
  done
  if ! "$ready"; then cat "$state/app.log" >&2; exit 1; fi
  GOMNIUM_SMOKE_NONCE="$nonce" GOMNIUM_DEMO_ADMINISTRATOR_PASSWORD="$admin" node frontend/tests/live/employees.mjs
fi
