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

Run `bun scripts/parity.ts` at the root after changing any shared feature.
Both native suites read the same JSON-compatible YAML files directly.
Register a new adapter with `sharedCases` in Bun and `verifyCases`
in Swift. Both helpers await verification and support asynchronous cases.
With `BOUNDEDKIT_PARITY=1` each adapter prints one `BOUNDEDKIT_CASE <id>`
line to standard output after checking the scenario. The checker runs
both suites, verifies their exit codes and compares each execution report
to the specification inventory. Prove failures for skipped, duplicate and
missing cases when changing the checker. See [fixture conventions](../spec/README.md).

Run `scripts/check-consumers.sh` for packaging changes with Bun, Node
and SwiftPM installed. It builds an independent Swift executable and checks
the actual Bun tarball in a temporary consumer. Use only the SwiftPM,
Bun and Node.js command-line runtimes for consumer checks.
Use fixed IDs for package checks. The generated ID case covers restoration
in BoundedKit. Leave the runtime's UUID implementation to its provider.

Compile examples as separate consumers with `scripts/run-examples.sh --build-only`.
Omit the flag to run both standalone demos. Unit tests, shared fixtures,
integration tests and package probes use neutral data only.
Keep build products out of Git. Each verification workflow runs directly
on PRs. Release Please calls the same four workflows on pushes to main.
Check the workflow files with actionlint after changing triggers or job
permissions. See the [release guide](../docs/releases.md) for the live
workflow and the built-in token's approval behavior.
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
Compare both quick starts before and after appending the application snippets.
Compile the DocC and packaged README snippets against the public packages.

For a skill review, point `CODEX_HOME` at a fresh temporary directory
before following the skill installation steps. Check that Codex lists
all three enabled skills from each project. Run each installed language
skill's copy helper, check that it refuses an existing destination, and
build and run the copies. This checks discovery and the shipped templates.

Apply the shared and matching language guidance to one neutral operation
in each consumer. For a capacity change, verify that a successful update
keeps the previous snapshot and preserves the root and child key kinds
through storage. Also check invalid input before lookup, rejection before
saving and an invalid stored record. Run the consumer's native test suite.
Keep these observations separate from library parity and automatic skill
selection by a model.
