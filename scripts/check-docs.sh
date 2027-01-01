#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."
# DocC needs extension symbols to resolve BoundedKit's factories on Swift.Result.
swift package dump-symbol-graph --emit-extension-block-symbols
graph=$(find .build -name BoundedKit.symbols.json -type f -print -quit)
test -s "$graph"
xcrun docc convert swift/Sources/BoundedKit/BoundedKit.docc \
  --additional-symbol-graph-dir "$(dirname "$graph")" \
  --output-dir .build/BoundedKit.doccarchive \
  --warnings-as-errors
