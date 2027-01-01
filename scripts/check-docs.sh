#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."
swift package dump-symbol-graph
graph=$(find .build -name BoundedKit.symbols.json -type f -print -quit)
test -s "$graph"
xcrun docc convert swift/Sources/BoundedKit/BoundedKit.docc \
  --additional-symbol-graph-dir "$(dirname "$graph")" \
  --output-dir .build/BoundedKit.doccarchive \
  --warnings-as-errors
