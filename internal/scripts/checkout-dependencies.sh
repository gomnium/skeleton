#!/usr/bin/env bash
set -euo pipefail
skeleton=$(cd "$(dirname "$0")/../.." && pwd)
source "$skeleton/internal/tooling/framework-revision.env"

checkout_revision() {
  local repo=$1 revision=$2 destination=$3 temp object_format=sha1
  [[ "$revision" =~ ^([0-9a-f]{40}|[0-9a-f]{64})$ ]] || { echo "Invalid revision for $repo" >&2; return 1; }
  if [[ ${#revision} == 64 ]]; then object_format=sha256; fi
  temp=$(mktemp -d "${destination}.XXXXXXXX")
  (
    trap 'rm -rf "$temp"' EXIT
    git init -q --object-format="$object_format" "$temp"
    git -C "$temp" remote add origin "https://github.com/$repo.git"
    git -C "$temp" fetch -q --depth 1 origin "$revision"
    git -C "$temp" checkout -q --detach FETCH_HEAD
    [[ "$(git -C "$temp" rev-parse HEAD)" == "$revision" && ! -e "$destination" ]]
    mv "$temp" "$destination"
  )
}

cd "$skeleton/.."
if [[ "${1:-}" == --image ]]; then
  checkout_revision "$FRAMEWORK_PROJECT_PATH" "${FRAMEWORK_COMMIT:-$FRAMEWORK_IMAGE_REVISION}" gomnium
  mkdir -p "$skeleton/extensions"
  checkout_revision gomnium/plugin-administration "$ADMINISTRATION_REVISION" "$skeleton/extensions/administration"
else
  git -C "$skeleton" submodule sync -- extensions/administration
  git -C "$skeleton" submodule update --init -- extensions/administration
  if [[ ! -f gomnium/go.mod ]]; then
    git clone --branch "$FRAMEWORK_REF" "https://github.com/$FRAMEWORK_PROJECT_PATH.git" gomnium
  fi
fi
if [[ ! -f vue/package.json ]]; then
  checkout_revision gomnium/vue "$VUE_REVISION" vue
fi
