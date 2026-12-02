#!/bin/sh
# Invoked on vm-ai by the shared build/deploy template, after image build.
set -eu
test -s .env || { echo 'Shared template generated .env is missing' >&2; exit 1; }
docker network inspect proxy > /dev/null
compose() {
  docker compose --project-name gomnium-skeleton \
    --env-file .env -f docker-compose.yml "$@"
}
compose config --quiet
compose up -d --wait --wait-timeout 120 postgres
# No reset, rollback, seed, or migration-history rewriting.
compose run --rm --no-deps app migrate
