#!/bin/sh
# Invoked only after shared Compose up --wait has succeeded.
set -eu
: "${DEPLOY_ROOT_PATH:?}"
: "${DEPLOY_RELEASE_ID:?}"
case "$DEPLOY_RELEASE_ID" in *[!0-9a-f]*) exit 1;; esac
test "${#DEPLOY_RELEASE_ID}" -eq 40
printf '%s\n' "$DEPLOY_RELEASE_ID" > "$DEPLOY_ROOT_PATH/current-release"
printf 'Container ready. Preview URL: https://%s\n' "$APP_HOST_URL"
