# Testing

From `bun/` run `bun install --frozen-lockfile` and `bun run verify`.
Run individual steps with `bun run lint`, `bun run typecheck`, `bun test`
and `bun run build`. Lint includes Prettier. Declaration emit uses the
production configuration without Bun ambient types.

From the repository root run `swift build`, `swift test`,
`swift format lint --strict --recursive Package.swift swift scripts/consumers`
and `scripts/check-docs.sh`. The latter runs SwiftPM and Xcode's DocC with
warnings as errors. Use the public module for Swift Testing.
Keep reusable doubles inside the language projects.

For Go, run `gofmt -l boundedkit.go go scripts/consumers/go skills/boundedkit-go/assets/templates`,
`go mod tidy -diff`, `go mod verify`, `go vet ./...` and `go test -race ./...`
at the root.
Keep tests in `go/` in the external `boundedkit_test` package. Exercise the
root import path so missing aliases and forwarders fail in the consumer
API tests. For combined coverage, run `go test -coverpkg=./... ./go`.
Run `go test -fuzz=FuzzStringID -fuzztime=5s ./go` for a bounded
UTF-8 check. The separate consumer uses a local replacement for this
checkout. Run it with `GOWORK=off go run -C scripts/consumers/go .`.

Run `bun scripts/parity.ts` at the root after changing any shared feature.
All three suites read the same JSON-compatible YAML files directly.
Register a new adapter with `sharedCases` in Bun and Go or `verifyCases`
in Swift. Bun and Swift await asynchronous checks. Go runs a named subtest
per case. The checker uses `go test -v -count=1 ./...` for fresh reports.
With `BOUNDEDKIT_PARITY=1` each adapter prints one `BOUNDEDKIT_CASE <id>`
line to standard output after checking the scenario. The checker runs
all three suites, verifies their exit codes and compares each execution report
to the specification inventory. Prove failures for skipped, duplicate and
missing cases when changing the checker. See [fixture conventions](../spec/README.md).

Run `scripts/check-consumers.sh` for packaging changes with Bun, Node,
Go and SwiftPM installed. It runs independent Swift and Go executables
and checks the actual Bun tarball in a temporary consumer.
Use fixed IDs for package checks. The generated ID case covers restoration
in BoundedKit. Leave the runtime's UUID implementation to its provider.

Compile examples as separate consumers with `scripts/run-examples.sh --build-only`.
Omit the flag to run all three demos. The Go template is a separate module.
The script checks the copied module with `go mod tidy -diff`, then vets
and builds it. To run the template directly, use
`GOWORK=off go run -C skills/boundedkit-go/assets/templates .`.
Keep the library suites, shared fixtures and package probes domain-neutral.

### Go skill regressions

Run `scripts/check-go-skill.sh` with Bash and Go. It checks the skill's
metadata and setup commands, runs the demo in place, verifies the copied
files and module replacements, and runs the copied tests with the race
detector. It covers linked and detached installations, existing destinations,
failed module edits and an unrelated parent workspace in temporary directories.

The [template tests](../skills/boundedkit-go/assets/templates) belong to
the standalone example module. They travel with the copy and stay outside
the library and shared case count. To run just these tests in place, use
`GOWORK=off go test -C skills/boundedkit-go/assets/templates -race ./...`.
The [shared behavior workflow](../.github/workflows/parity.yml) checks the
skill on Linux with Go 1.26 and the in-place module on macOS with Go 1.27.

### CI and releases

Keep build products out of Git. Each verification workflow runs directly
on PRs. Release Please calls the same four workflows on pushes to main.
Check the workflow files with actionlint after changing triggers or job
permissions. See the [release guide](../docs/releases.md) for the live
workflow and the built-in token's approval behavior.

Run `scripts/check-go-tag.sh` with Bash, Git and jq. It uses a temporary
local remote to check Go tag creation, retries, release candidates,
major version paths and refusal to change conflicting tags. The Go job
runs the same checks on PRs and on main.

For publishing changes, simulate a release in a temporary copy. Check
that mismatched metadata fails, then build the archive and append
`--dry-run --offline` to both npm publish commands. Verify the intended
registries, public access and identical archive integrity. Use a placeholder
token only for GitHub Packages. Verify live npm releases with a clean
home directory and no credentials. Simulate the GitHub visibility job
locally with a stub for `gh api`.
Only an explicit public response should pass. Check private, missing and
unreadable responses and a transient failure followed by public.
Only record locally observed results or completed CI runs.

## Reviewing docs and skills in consumers

Use a temporary SwiftPM project beside a clean checkout and a separate
Bun project. Follow the [README](../README.md) installation steps as written.
Run `bun add @andireuter/boundedkit` in the Bun project with a clean home
directory and no credentials to verify the default install from npmjs.com.
Use a separate Go module with the local replacement from the README.
Compare all three quick starts before and after adding the application snippets.
Compile the DocC and packaged README snippets against the public packages.

For a skill review, point `CODEX_HOME` at a fresh temporary directory
before following the skill installation steps. Check that Codex lists
all four consumer skills as enabled from each project. Run each installed
language skill's copy helper, check that it refuses an existing destination,
and build and run the copies. For the Go helper, also check a standalone
skill directory without the checkout link. A missing sibling module should
fail before creating a destination. Run a valid copy with `GOWORK=off` under
an unrelated workspace and verify that the workspace stays unchanged.

Apply the shared and matching language guidance to one neutral operation
in each consumer. For a capacity change, verify that a successful update
keeps the previous snapshot and preserves the root and child key kinds
through storage. Also check invalid input before lookup, rejection before
saving and an invalid stored record. Run the consumer's native test suite.
Keep these observations separate from library parity and automatic skill
selection by a model.
