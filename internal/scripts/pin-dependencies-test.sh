#!/usr/bin/env bash
set -euo pipefail
source_dir=$(cd "$(dirname "$0")/../.." && pwd)
sandbox=$(mktemp -d)
trap 'rm -rf "$sandbox"' EXIT
unset GIT_DIR GIT_WORK_TREE GIT_INDEX_FILE
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
export GIT_AUTHOR_NAME=fixture GIT_AUTHOR_EMAIL=fixture@example.invalid
export GIT_COMMITTER_NAME=fixture GIT_COMMITTER_EMAIL=fixture@example.invalid

check() (
  format=$1
  mkdir -p "$sandbox/$format/skeleton/internal/"{tooling,scripts}
  cd "$sandbox/$format/skeleton"
  file=internal/tooling/framework-revision.env
  plugin=plugins/administration
  cp "$source_dir/$file" "$file"
  cp "$source_dir/internal/scripts/pin-dependencies.sh" internal/scripts/
  cp "$source_dir/Makefile" .
  git init -q --object-format="$format"
  for repo in ../gomnium ../vue "$plugin"; do
    git init -q --object-format="$format" "$repo"
    echo "$repo" > "$repo/fixture"
    git -C "$repo" add fixture
    git -C "$repo" commit -qm initial
  done
  git -C "$plugin" init -q --separate-git-dir="$sandbox/$format/plugin.git"
  old=$(git -C "$plugin" rev-parse HEAD)
  git update-index --add --cacheinfo "160000,$old,$plugin"
  git add "$file"
  git commit -qm initial
  git -C "$plugin" commit -q --allow-empty -m updated
  git -C ../vue checkout -q --detach

  before=$(git ls-files --stage)
  make pin-dependencies > "$sandbox/output"
  grep -Fq "git add $file $plugin" "$sandbox/output"
  grep -Fxq "FRAMEWORK_IMAGE_REVISION=$(git -C ../gomnium rev-parse HEAD)" "$file"
  grep -Fxq "VUE_REVISION=$(git -C ../vue rev-parse HEAD)" "$file"
  grep -Fxq "ADMINISTRATION_REVISION=$(git -C "$plugin" rev-parse HEAD)" "$file"
  [[ "$(git ls-files --stage)" == "$before" ]]
  cp "$file" "$sandbox/expected"
  make pin-dependencies >/dev/null
  cmp "$file" "$sandbox/expected"

  rejects() {
    if make pin-dependencies >"$sandbox/output" 2>&1; then
      echo "Expected pin-dependencies to reject $1" >&2
      exit 1
    fi
    grep -Fq "$1" "$sandbox/output"
    cmp "$file" "$sandbox/expected"
    [[ "$(git ls-files --stage)" == "$before" ]]
  }
  touch ../gomnium/untracked
  rejects ../gomnium
  rm ../gomnium/untracked
  echo changed >> ../vue/fixture
  git -C ../vue add fixture
  rejects ../vue
  git -C ../vue commit -qm changed
  echo changed >> "$plugin/fixture"
  rejects "$plugin"
  mv "$plugin/.git" "$sandbox/plugin-checkout"
  rejects "$plugin"
)

check sha1
check sha256
echo 'Dependency pin tests passed.'
