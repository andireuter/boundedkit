#!/usr/bin/env bash
set -euo pipefail

fail() {
  echo "Go release tag: $*" >&2
  exit 1
}

# Annotated tags have a second, peeled ref for the target commit.
tag_commit() {
  local ref="refs/tags/$1"
  git ls-remote --tags origin "$ref" "$ref^{}" |
    awk -v ref="$ref" '$2 == ref { tag = $1 } $2 == ref "^{}" { commit = $1 }
      END { print commit ? commit : tag }'
}

version=${1:?expected a bare release version}
sha=${2:?expected a release commit}
number='(0|[1-9][0-9]*)'
identifier="($number|[0-9]*[A-Za-z-][0-9A-Za-z-]*)"
semver="^$number[.]$number[.]$number(-$identifier([.]$identifier)*)?$"
[[ $version =~ $semver ]] || fail "invalid release version $version"
[[ $(git rev-parse HEAD) == "$sha" ]] || fail "checkout differs from $sha"
jq -e --arg version "$version" '.["."] == $version' .release-please-manifest.json > /dev/null ||
  fail "manifest differs from $version"

major=${version%%.*}
module=github.com/andireuter/boundedkit
if [[ $major != 0 && $major != 1 ]]; then
  module="$module/v$major"
fi
grep -Fxq "module $module" go.mod || fail "expected root module $module"

swift_commit=$(tag_commit "$version")
[[ $swift_commit == "$sha" ]] || fail "SwiftPM tag $version is missing or differs from $sha"
go_commit=$(tag_commit "v$version")
if [[ -z $go_commit ]]; then
  # Never force an update, even if a concurrent run creates the tag.
  git push --no-follow-tags origin "$sha:refs/tags/v$version"
  go_commit=$(tag_commit "v$version")
fi
[[ $go_commit == "$sha" ]] || fail "Go tag v$version does not point to $sha"
echo "Verified $version and v$version at $sha"
