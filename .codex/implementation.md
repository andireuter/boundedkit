# Implementation status

Work on `codex/build-boundedkit` targets `main`. See the [API guide](../docs/api.md)
and [verification matrix](parity.md).

| Milestone | Status | Scope |
| --- | --- | --- |
| 01 Repository foundation | Complete locally | Official CLI initialization, package layout, contributor guidance and four CI workflows |
| 02 Shared specifications and parity infrastructure | Complete locally | Versioned contracts, execution checks and EntityId |
| 03 Domain building blocks | Complete locally | Entity, AggregateRoot, ValueObject, Result, repositories and services |
| 04 Application layer | Complete locally | Typed use cases, errors and ordered validation |
| 05 Infrastructure layer | Complete locally | Typed mapping |
| 06 Integration and examples | Complete locally | Neutral integration cases and standalone runnable examples |
| 07 Documentation and Codex skills | Complete locally | Installation, quick starts, DocC, three skills and two templates |
| 08 Compatibility and release preparation | Complete locally | Independent package consumers, artifact audit and version 1.0.0 |
| 09 Contract review | Complete locally | Result, use cases, validation and mapping including both TypeScript fixes |
| 10 Developer experience | Complete locally | Installation, quick starts, API documentation and skills in consumer projects |

## Verification baseline

Bun 1.5.0 with TypeScript 6.0.3 passed frozen installation, lint,
type checking, 88 tests, ESM build and declaration emit.
Swift 6.4.4 passed build, formatting, 19 tests with Swift Testing,
warnings-as-errors and DocC validation on macOS ARM64.
Both suites executed the 77 cases recorded in the matrix.

The library source type-checked for all five minimum Apple deployment
targets. An independent SwiftPM executable ran on macOS. A packed ESM
consumer passed strict NodeNext declaration checks and ran in Bun and Node.js
26.5.0. Installing the 1.0.0 archive added only BoundedKit.

The initial v1 verification ran in a fresh copy without local build artifacts.
Skipping one case in either suite failed parity and reported the missing ID.
All five workflows passed actionlint locally.
Hosted CI passed for 1.0.0. On-device testing beyond the host Mac
remains unverified.

## Milestone 03 decisions

Entity compares concrete type and immutable identity. AggregateRoot distinguishes
roots from children, leaving invariant checks and snapshot construction to
concrete models. Value objects use named properties with synthesized equality
in Swift or an explicit field comparison in TypeScript. The consumer checks
exercise these types across package boundaries.

Use Swift.Result with factory extensions and a discriminated TypeScript
union for operations, including void completion. Keep repository and
service contracts in the bounded context. Test-only BatchRepository
and Throughput demonstrate these decisions in both languages.

## Application and infrastructure

The application contracts use typed input, output and failures. Validators
return void success. Decorators preserve the first failure and call order.
Mapper restores a validated domain model from a record and projects a
record from a valid model. The six integration cases use a batch and
items to check success and refusal paths without any example dependencies.

## Milestone 09 verification

Swift and TypeScript passed the same 32 cases covering Result, use cases,
validation, mapping and their integration. The additional record case
checks a successful payload with name and message fields. Both compilers
rejected passing this record as a failure, narrowing the input through a
second decorator reference and widening the failure type through one.
The packed TypeScript consumer checks these errors and verifies generic
forwarding of a custom error. Swift already enforced both contracts.

## Milestone 10 verification

The [README](../README.md) installation steps worked in fresh sibling
projects with SwiftPM and Bun. Both quick starts printed `true`, `false`,
`8` and `Negative capacity` after adding the application snippets. The
packaged Bun README and Swift DocC examples compiled and ran. The
[API guide](../docs/api.md), DocC topics and TypeScript entry point cover
the same ten public concepts. DocC passed with warnings treated as errors.

All three skills passed metadata validation. Codex CLI 0.174.0 listed
each enabled skill from both consumer directories using an isolated
installation. Both template helpers preserved existing directories and
both copied demos ran. The shared skill and each language guide informed
a separate consumer exercise. Four cases passed in Swift Testing and four
in Bun covering a successful change and record round trip, validation
before lookup, rejection before saving and failure to restore an invalid
record. These temporary checks are separate from the 77 shared cases.

## Release automation

[Release Please](../docs/releases.md) manages one root release for both
languages. Local simulations produced a 1.0.0 release PR and tag, followed
by independent patch, minor and major scenarios. A maintenance-only change
produced no PR. The Bun check rejected a version mismatch. A simulated
1.1.0 package built with the frozen lockfile, installed in a fresh consumer
and passed parity. These simulations created no GitHub releases or tags.
The repository allows Actions to create PRs with a read-only token default.

The workflow publishes the released Bun archive to GitHub Packages.
Local offline npm dry runs for 1.0.0 and 1.1.0 each included the 15
expected files. A fresh Bun consumer installed the 1.0.0 archive.
The release checks rejected mismatched commits, tags, manifest versions,
package names, versions and registries. The 1.0.0 dry run requested
public access. Simulated GitHub responses confirmed the separate
visibility job passes only for public packages, including after a
transient error. The hosted release workflow published 1.0.0 to
GitHub Packages and confirmed public visibility. The SwiftPM consumer
resolved the public tag to the release commit.

The npm organization accepted the same 1.0.0 archive as the initial
public npm release. The updated workflow uses separate publish jobs for
a single Bun archive. Local dry runs matched the build's SHA-512 integrity
on both registries and rejected mismatched version, name, repository,
registry and access settings.
