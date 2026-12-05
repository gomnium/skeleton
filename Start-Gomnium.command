#!/bin/bash
set -eu
exec /bin/bash "$(dirname "$0")/dev/start.sh" "$@"
