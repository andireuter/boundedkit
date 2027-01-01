#!/usr/bin/env bash
set -euo pipefail

if [[ $# != 1 || -z "$1" ]]; then
  echo "Usage: $0 <new-example-directory>" >&2
  exit 64
fi
template="$(cd "$(dirname "$0")/../assets/templates" && pwd)"
destination=$1
if [[ -e "$destination" || -L "$destination" ]]; then
  echo "Destination already exists. Choose a new directory." >&2
  exit 73
fi
mkdir -p "$(dirname "$destination")"
mkdir -- "$destination"
cp -R "$template/." "$destination/"
