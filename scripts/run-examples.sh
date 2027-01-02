#!/usr/bin/env bash
set -euo pipefail

if [[ $# -gt 1 || ( $# -eq 1 && "$1" != "--build-only" ) ]]; then
  echo "Usage: $0 [--build-only]" >&2
  exit 64
fi

cd "$(dirname "$0")/.."
root=$PWD
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
ln -s "$root" "$work/boundedkit"
skills/boundedkit-swift/scripts/copy_templates.sh "$work/swift-example"
skills/boundedkit-bun/scripts/copy_templates.sh "$work/bun-example"
skills/boundedkit-go/scripts/copy_templates.sh "$work/go-example"

GOWORK=off go mod tidy -C "$work/go-example" -diff
GOWORK=off go vet -C "$work/go-example" ./...
GOWORK=off go build -C "$work/go-example" -o "$work/go-demo" .
if [[ $# == 0 ]]; then
  "$work/go-demo"
fi

swift format lint --strict --recursive skills/boundedkit-swift/assets/templates
swift build --package-path "$work/swift-example" -Xswiftc -warnings-as-errors
if [[ $# == 0 ]]; then
  swift run --package-path "$work/swift-example" --skip-build Example
fi

cd "$root/bun"
bun run build
bun pm pack --destination "$work" --ignore-scripts --quiet
cd "$work/bun-example"
package=node_modules/@andireuter/boundedkit
mkdir -p "$package"
tar -xzf "$work"/*.tgz -C "$package" --strip-components=1
"$root/bun/node_modules/.bin/tsc" --strict --target ES2022 --module ESNext \
  --moduleResolution bundler --exactOptionalPropertyTypes --noImplicitOverride \
  --noUncheckedIndexedAccess --noImplicitReturns --verbatimModuleSyntax \
  --lib ES2022 --typeRoots "$root/bun/node_modules/@types" --types bun \
  --skipLibCheck --noEmit src/*.ts
bun build src/demo.ts --target=node --format=esm --outfile="$work/example.mjs"
if [[ $# == 0 ]]; then
  bun "$work/example.mjs"
fi
