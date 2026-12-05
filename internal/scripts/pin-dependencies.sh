#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../.."
file=internal/tooling/framework-revision.env
plugin=plugins/administration
export GIT_OPTIONAL_LOCKS=0

fail() { printf '%s\n' "$*" >&2; exit 1; }

clean_head() {
  local repo=$1 changes head
  # Without this check Git can select the parent of an empty submodule directory.
  [[ -e "$repo/.git" ]] || fail "Missing Git checkout at $repo."
  head=$(git -C "$repo" rev-parse --verify 'HEAD^{commit}') || fail "No commit in $repo."
  [[ "$head" =~ ^([0-9a-f]{40}|[0-9a-f]{64})$ ]] || fail "Invalid commit in $repo."
  changes=$(git -C "$repo" status --porcelain --untracked-files=normal --ignore-submodules=none) ||
    fail "Cannot inspect $repo."
  [[ -z "$changes" ]] || fail "$repo has uncommitted changes. Select a clean commit before pinning."
  printf '%s\n' "$head"
}

[[ -e .git ]] || fail "Run this target in a Skeleton Git checkout."
link=$(git ls-files --stage -- "$plugin")
[[ "$link" =~ ^160000[[:space:]][0-9a-f]+[[:space:]]0[[:space:]]plugins/administration$ ]] ||
  fail "Expected a tracked submodule at $plugin."
framework=$(clean_head ../gomnium)
vue=$(clean_head ../vue)
administration=$(clean_head "$plugin")

# Keep project and branch settings. Replace the file only after all three
# assignments and all three working trees have been checked.
tmp=$(mktemp "$file.XXXXXX")
trap 'rm -f "$tmp"' EXIT
cp -p "$file" "$tmp"
awk -F= -v framework="$framework" -v vue="$vue" -v plugin="$administration" '
  BEGIN {
    pins["FRAMEWORK_IMAGE_REVISION"] = framework
    pins["VUE_REVISION"] = vue
    pins["ADMINISTRATION_REVISION"] = plugin
  }
  $1 in pins { seen[$1]++; print $1 "=" pins[$1]; next }
  { print }
  END { for (key in pins) if (seen[key] != 1) exit 1 }
' "$file" > "$tmp" || fail "Expected each revision exactly once in $file."
if ! cmp -s "$file" "$tmp"; then mv "$tmp" "$file"; fi
printf '%s\n' "Recorded local commits in $file. Nothing was staged." \
  "Confirm all three commits are published before Docker or CI. Review and stage the pins and submodule together." \
  "  git add $file $plugin"
