#!/usr/bin/env bash
set -euo pipefail

unset CDPATH
create_tag="$(cd -P "$(dirname "$0")" && pwd)/create-go-tag.sh"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
export GIT_ALLOW_PROTOCOL=file GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
git init -q --bare "$work/origin.git"
git init -q "$work/release"
cd "$work/release"
git config user.name "Release test"
git config user.email "release@example.com"
git remote add origin "$work/origin.git"

release() {
  printf '{".":"%s"}\n' "$1" > .release-please-manifest.json
  printf 'module github.com/andireuter/boundedkit%s\n' "${2:-}" > go.mod
  git add .release-please-manifest.json go.mod
  git commit -qm "Release $1"
  sha=$(git rev-parse HEAD)
}

reject() {
  local reason=$1 before
  shift
  before=$(git ls-remote --tags origin)
  if "$create_tag" "$@" > "$work/log" 2>&1; then
    echo "Unexpectedly accepted $*" >&2
    exit 1
  fi
  grep -Fq "$reason" "$work/log" || { cat "$work/log" >&2; exit 1; }
  [[ $(git ls-remote --tags origin) == "$before" ]]
}

release 1.1.0
first=$sha
reject "SwiftPM tag" 1.1.0 "$sha"
git push -q origin "$sha:refs/tags/1.1.0"
reject "invalid release version" v1.1.0 "$sha"
reject "invalid release version" 1.01.0 "$sha"
reject "manifest differs" 1.1.1 "$sha"
reject "checkout differs" 1.1.0 HEAD
"$create_tag" 1.1.0 "$sha"
"$create_tag" 1.1.0 "$sha"
[[ $(git --git-dir="$work/origin.git" rev-parse refs/tags/1.1.0) == "$first" ]]
[[ $(git --git-dir="$work/origin.git" rev-parse refs/tags/v1.1.0) == "$first" ]]

release 1.2.0-rc.1
git tag -a 1.2.0-rc.1 -m 'SwiftPM release candidate'
git push -q origin refs/tags/1.2.0-rc.1
"$create_tag" 1.2.0-rc.1 "$sha"
[[ $(git --git-dir="$work/origin.git" rev-parse refs/tags/v1.2.0-rc.1) == "$sha" ]]

release 1.2.0
git push -q origin "$sha:refs/tags/1.2.0" "$first:refs/tags/v1.2.0"
reject "Go tag v1.2.0" 1.2.0 "$sha"
release 1.2.1
git push -q origin "$first:refs/tags/1.2.1"
reject "SwiftPM tag" 1.2.1 "$sha"
release 2.0.0
git push -q origin "$sha:refs/tags/2.0.0"
reject "expected root module" 2.0.0 "$sha"
release 2.0.1 /v2
git push -q origin "$sha:refs/tags/2.0.1"
"$create_tag" 2.0.1 "$sha"
