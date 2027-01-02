#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."
root=$PWD
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

GOWORK=off go run -C scripts/consumers/go .

swift run --package-path scripts/consumers/swift --scratch-path "$work/swift" \
  -Xswiftc -warnings-as-errors Consumer

cd "$root/bun"
bun run build
cmp LICENSE ../LICENSE
bun pm pack --destination "$work" --ignore-scripts

cd "$work"
package=node_modules/@andireuter/boundedkit
mkdir -p "$package"
tar -xzf ./*.tgz -C "$package" --strip-components=1
test -s "$package/dist/index.d.ts"
test -s "$package/dist/index.js"
cmp "$package/LICENSE" "$root/LICENSE"
cp "$root/scripts/consumers/consumer.mts" .
"$root/bun/node_modules/.bin/tsc" --strict --lib ES2022 --target ES2022 --module NodeNext consumer.mts

bun consumer.mjs
node consumer.mjs
node --input-type=commonjs -e 'import("@andireuter/boundedkit").then(({ EntityId }) => {
  if (new EntityId(0).value !== 0) throw new Error("Dynamic import failed")
})'
echo "Go, SwiftPM, declarations, Bun and Node.js passed."
