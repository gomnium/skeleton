#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../.."
source internal/tooling/framework-revision.env
git check-ref-format "refs/heads/$FRAMEWORK_REF"
result=$(git ls-remote --exit-code --refs "https://github.com/$FRAMEWORK_PROJECT_PATH.git" "refs/heads/$FRAMEWORK_REF")
read -r sha ref <<< "$result"
[[ "$sha" =~ ^([0-9a-f]{40}|[0-9a-f]{64})$ && "$ref" == "refs/heads/$FRAMEWORK_REF" && "$result" != *$'\n'* ]]
printf 'sha=%s\n' "$sha" >> "${GITHUB_OUTPUT:?}"
# Docker builds from a plain clone fetch this same submodule commit explicitly.
[[ "$(git rev-parse HEAD:extensions/administration)" == "$ADMINISTRATION_REVISION" ]]
