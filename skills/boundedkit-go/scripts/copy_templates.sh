#!/usr/bin/env bash
set -euo pipefail

if [[ $# != 1 || -z "$1" ]]; then
  echo "Usage: $0 <new-example-directory>" >&2
  exit 64
fi
unset CDPATH
template="$(cd -P "$(dirname "$0")/../assets/templates" && pwd)"
destination=$1
if [[ "$destination" != /* ]]; then
  destination="$PWD/$destination"
fi
if [[ -e "$destination" || -L "$destination" ]]; then
  echo "Destination already exists. Choose a new directory." >&2
  exit 73
fi

module=github.com/andireuter/boundedkit
is_boundedkit_checkout() {
  [[ -f "$1/go.mod" ]] && grep -Fqx "module $module" "$1/go.mod"
}

# Keep sibling projects portable. A linked skill can also use its own checkout.
parent="$(dirname "$destination")"
checkout="$(cd "$template/../../../.." && pwd)"
if is_boundedkit_checkout "$checkout" && [[ ! "$parent/boundedkit" -ef "$checkout" ]]; then
  replacement=$checkout
elif is_boundedkit_checkout "$parent/boundedkit"; then
  replacement=../boundedkit
else
  echo "Copy beside a boundedkit checkout containing the Go module, or link the skill from that checkout." >&2
  exit 66
fi

# Resolve the module before creating anything so a failed edit can be retried.
manifest="$(GOWORK=off go mod edit -C "$template" -replace="$module=$replacement" -print)"
mkdir -p "$parent"
mkdir "$destination"
cp "$template/"*.go "$template/LICENSE" "$destination/"
printf '%s\n' "$manifest" > "$destination/go.mod"
