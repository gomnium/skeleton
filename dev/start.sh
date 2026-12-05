#!/bin/bash
# Open in Finder or run from Terminal. Compatible with macOS system Bash.
set -euo pipefail
cd "$(dirname "$0")/.."
umask 077

fail() { printf '%s\n' "$*" >&2; exit 1; }
dev=false
workspace=false
encrypt_settings=false
for option in "$@"; do
  case "$option" in
    --dev) dev=true ;;
    --workspace) workspace=true ;;
    --encrypt-settings) encrypt_settings=true ;;
    *) fail "Usage: ./Start-Gomnium.command [--dev] [--workspace] [--encrypt-settings]" ;;
  esac
done
# Keep the optional server secret and import path out of npm, Vite and build processes.
settings_key=${SKELETON_ADMINISTRATION_KEY:-}
settings_import=${SKELETON_UPTIME_IMPORT:-}
unset SKELETON_ADMINISTRATION_KEY SKELETON_UPTIME_IMPORT
if "$encrypt_settings" && [[ -z "$settings_key" ]]; then
  fail "Set SKELETON_ADMINISTRATION_KEY to your persistent server key first."
fi
if "$workspace"; then
  for source in ../gomnium/go.mod ../vue/package.json plugins/administration/go.mod; do
    [[ -f "$source" ]] || fail "Missing workspace source: $source"
  done
else
  make deps
fi

export PATH="/opt/homebrew/bin:/usr/local/bin:$PATH"
command -v brew >/dev/null || fail "Install Homebrew from https://brew.sh and open this launcher again."
brew_root=$(brew --prefix)
missing=()
[[ -x "$brew_root/opt/go/bin/go" ]] || missing+=(go)
[[ -x "$brew_root/opt/node@22/bin/npm" ]] || missing+=(node@22)
[[ -x "$brew_root/opt/postgresql@18/bin/pg_ctl" ]] || missing+=(postgresql@18)
if (( ${#missing[@]} )); then
  printf 'Installing local development tools with Homebrew: %s\n' "${missing[*]}"
  brew install "${missing[@]}"
fi
export PATH="$brew_root/opt/go/bin:$brew_root/opt/node@22/bin:$brew_root/opt/postgresql@18/bin:$PATH"
port=${GOMNIUM_MAC_PORT:-8080}
[[ "$port" =~ ^[1-9][0-9]{0,4}$ ]] && (( port <= 65535 )) || fail "GOMNIUM_MAC_PORT must be between 1 and 65535."
if /usr/sbin/lsof -nP -iTCP:"$port" -sTCP:LISTEN >/dev/null; then
  fail "Port $port is in use. Run GOMNIUM_MAC_PORT=8081 ./Start-Gomnium.command to use another port."
fi

state="${GOMNIUM_MAC_STATE_DIR:-$HOME/Library/Application Support/Gomnium Skeleton/local-dev}"
mkdir -p "$state"
chmod 700 "$state"
# macOS shlock acquires the lock atomically and reclaims it after a dead launcher.
lock="$state/launcher.lock"
/usr/bin/shlock -f "$lock" -p "$$" || fail "Another local Gomnium launcher is running."
socket_dir=''
pg_started=false
app_pid=''
vite_pid=''
cleanup() {
  if [[ -n "$vite_pid" ]]; then
    kill -TERM "$vite_pid" 2>/dev/null || true
    wait "$vite_pid" 2>/dev/null || true
  fi
  if [[ -n "$app_pid" ]]; then
    kill -TERM "$app_pid" 2>/dev/null || true
    wait "$app_pid" 2>/dev/null || true
  fi
  if "$pg_started"; then pg_ctl -D "$state/data" -m fast -w stop || return; fi
  if [[ -n "$socket_dir" ]]; then rmdir "$socket_dir" 2>/dev/null || true; fi
  rm -f "$lock"
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM HUP

if "$dev"; then
  [[ "$port" != 5173 ]] || fail "Development mode uses port 5173 for Vite. Choose another API port."
  if /usr/sbin/lsof -nP -iTCP:5173 -sTCP:LISTEN >/dev/null; then fail "Port 5173 is already in use."; fi
  make tmp/bin/air
fi
# Use the same origin for local demo credentials, session cookies and sign-in.
export VITE_GOMNIUM_LOCAL_DEMO=1
make frontend
go build -o "$state/gomnium-skeleton" .
if [[ ! -f "$state/data/PG_VERSION" ]]; then
  initdb -D "$state/data" -U gomnium --encoding=UTF8 --locale=C --auth-local=trust --auth-host=scram-sha-256
fi
socket_dir=$(mktemp -d /tmp/gomnium-pg.XXXXXXXX)
# Only this account can access the socket. No PostgreSQL TCP listener.
pg_ctl -D "$state/data" -l "$state/postgres.log" \
  -o "-p 5432 -k $socket_dir -c listen_addresses='' -c unix_socket_permissions=0700" -w start
pg_started=true
export DATABASE_URL="postgres:///postgres?host=$socket_dir&port=5432&user=gomnium&sslmode=disable"
export GOMNIUM_APP__ENVIRONMENT=development GOMNIUM_SERVER__HOST=127.0.0.1 GOMNIUM_SERVER__PORT="$port"
export GOMNIUM_BACKEND="http://127.0.0.1:$port"
export GOMNIUM_ORIGIN="$GOMNIUM_BACKEND"
if "$dev"; then export GOMNIUM_ORIGIN=http://127.0.0.1:5173; fi
for role in employee manager administrator; do
  password_file="$state/$role.password"
  if [[ ! -e "$password_file" ]]; then
    password_tmp=$(mktemp "$state/.password.XXXXXXXX")
    openssl rand -hex 24 | tr -d '\n' > "$password_tmp"
    mv "$password_tmp" "$password_file"
  fi
  upper=$(printf '%s' "$role" | tr '[:lower:]' '[:upper:]')
  export "GOMNIUM_DEMO_${upper}_LOGIN=$role"
  export "GOMNIUM_DEMO_${upper}_PASSWORD=$(cat "$password_file")"
done
"$state/gomnium-skeleton" migrate
if "$encrypt_settings"; then
  SKELETON_ADMINISTRATION_KEY="$settings_key" "$state/gomnium-skeleton" encrypt-settings
  exit
fi
# Refresh demo role grants once when upgrading an existing review database.
seed_stamp="$state/data/.gomnium-demo-administration-v2"
if [[ ! -f "$seed_stamp" ]]; then
  "$state/gomnium-skeleton" seed
  touch "$seed_stamp"
fi
if "$workspace" && [[ "${GOMNIUM_MAC_REVIEW_TESTS:-0}" == 1 ]]; then
  printf '%s\n' 'Checking service account permissions, concurrent limits, and endpoint reporting in a separate disposable database…'
  GOMNIUM_TEST_POSTGRES_SOCKET="$socket_dir" go test -race -tags=localreview -count=1 -run '^TestPostgresAPIKeys$' ./tests
fi
if "$workspace" && [[ "${GOMNIUM_MAC_CHECK_SLOW_QUERIES:-0}" == 1 ]]; then
  echo 'Checking slow query capture against local PostgreSQL…'
  go test -tags=localreview -count=1 -run '^TestPostgresSlowQueries$' .
fi
unset GOMNIUM_DEMO_MANAGER_PASSWORD
export GOMNIUM_SHOW_LOCAL_DEMO_LOGINS=1
if "$dev"; then
  # The launcher owns the private database settings. Air inherits them directly.
  sed '/^env_files =/d' .air.toml > tmp/air-local.toml
  (unset GOMNIUM_DEMO_EMPLOYEE_PASSWORD GOMNIUM_DEMO_ADMINISTRATOR_PASSWORD DATABASE_URL; cd frontend && exec node node_modules/vite/bin/vite.js) &
  vite_pid=$!
  # Apply embedded migrations to the private dev database on every rebuild.
  SKELETON_ADMINISTRATION_KEY="$settings_key" SKELETON_UPTIME_IMPORT="$settings_import" ./tmp/bin/air -c tmp/air-local.toml \
    --build.cmd 'go build -o ./tmp/gomnium-skeleton . && ./tmp/gomnium-skeleton migrate' &
else
  SKELETON_ADMINISTRATION_KEY="$settings_key" SKELETON_UPTIME_IMPORT="$settings_import" "$state/gomnium-skeleton" serve &
fi
app_pid=$!
unset GOMNIUM_DEMO_EMPLOYEE_PASSWORD GOMNIUM_DEMO_ADMINISTRATOR_PASSWORD GOMNIUM_SHOW_LOCAL_DEMO_LOGINS
for (( attempt=0; attempt<45; attempt++ )); do
  kill -0 "$app_pid" 2>/dev/null || fail "The Go server exited during startup."
  if [[ -n "$vite_pid" ]]; then kill -0 "$vite_pid" 2>/dev/null || fail "Vite exited during startup."; fi
  if curl -fsS --max-time 2 "$GOMNIUM_BACKEND/health/ready" >/dev/null 2>&1; then
    if ! curl -fsS --max-time 2 "$GOMNIUM_ORIGIN/" >/dev/null 2>&1; then sleep 1; continue; fi
    for asset in main.js style.css; do
      curl -fsS --max-time 5 "$GOMNIUM_BACKEND/assets/app/$asset" >/dev/null
    done
    printf '\nOpen %s\nThe sign-in page shows the local employee and administrator logins.\nPress Ctrl+C here to stop the app and its database.\n' "$GOMNIUM_ORIGIN"
    open "$GOMNIUM_ORIGIN" || true
    wait "$app_pid"
    exit $?
  fi
  sleep 1
done
fail "The app did not become ready at $GOMNIUM_BACKEND/health/ready."
