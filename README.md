# BoundedKit

BoundedKit is a lightweight Domain-Driven Design toolkit for **Swift** and
**TypeScript with Bun**. Both libraries implement the same [behavioral
specifications](spec/README.md) independently and have zero production
dependencies.

Model a bounded context in its own language. Give entities stable identities,
put invariants on aggregate roots and compose application operations from
typed rules. Your application chooses its lifecycle, dependency injection,
storage and transport.

The Swift and TypeScript packages share one [release version](docs/releases.md).
See the [API guide](docs/api.md), [implementation status](.codex/implementation.md)
and [feature matrix](.codex/parity.md).

## Installation

The local examples assume your project directory and the `boundedkit` checkout
share a parent directory. Adjust the relative paths for other layouts.

### Swift 6

In Xcode, add the checkout root as a local package and link the
`BoundedKit` product to your target. The [manifest](Package.swift) supports
iOS 16, macOS 13, tvOS 16, watchOS 9 and visionOS 1 or later.

For a new command-line example, create a directory named `swift-example`
beside `boundedkit` and save the following as `swift-example/Package.swift`.
In an existing SwiftPM project, add the package to the manifest's
`dependencies` and the product to your target's `dependencies`.

```swift
// swift-tools-version: 6.0
import PackageDescription

let package = Package(
  name: "QuickStart",
  platforms: [.macOS(.v13)],
  dependencies: [.package(path: "../boundedkit")],
  targets: [
    .executableTarget(
      name: "QuickStart",
      dependencies: [.product(name: "BoundedKit", package: "boundedkit")]
    )
  ]
)
```

### TypeScript with Bun

Install from [npm](https://www.npmjs.com/package/@andireuter/boundedkit)
without signing in.

```sh
bun add @andireuter/boundedkit
```

If you previously mapped `@andireuter` to GitHub Packages in `.npmrc`,
remove that mapping to use npm. [GitHub Packages](bun/README.md#install-from-github-packages)
remains available with authentication.

#### Install from a local checkout

From your Bun project directory, build the local package with Bun 1.5.0
and install the archive. For a new example, start in an empty directory
named `bun-example` beside `boundedkit`.

```sh
(cd ../boundedkit/bun && bun install --frozen-lockfile && bun run build)
archive=$(cd ../boundedkit/bun && bun pm pack --quiet)
bun add "../boundedkit/bun/$archive"
```

Keep the archive available for subsequent installs.

The [package](bun/README.md) exports ES2022 modules and TypeScript
declarations through one entry point. Node.js consumers can use ESM too.
CommonJS callers can use `await import("@andireuter/boundedkit")` in an
async function. Both paths resolve to the same constructors.

## Quick start

A batch can change capacity while retaining its identity. Model the capacity
as a value. Restore the original identifier when constructing the next
snapshot.

### Swift

Create `Sources/QuickStart/main.swift` in `swift-example`, then run
`swift run QuickStart` from `swift-example`.

```swift
import BoundedKit

struct Capacity: ValueObject, Sendable {
  let count: Int
}

final class Batch: AggregateRoot {
  let capacity: Capacity

  init(capacity: Capacity, id: EntityId) {
    self.capacity = capacity
    super.init(id: id)
  }
}

let original = Batch(capacity: Capacity(count: 4), id: EntityId("batch-1"))
let updated = Batch(capacity: Capacity(count: 8), id: original.id)
print(original == updated) // true
print(original.capacity == updated.capacity) // false
```

### TypeScript

Save this as `main.ts` in `bun-example` and run `bun main.ts` there.

```ts
import { AggregateRoot, EntityId, ValueObject } from "@andireuter/boundedkit"

class Capacity extends ValueObject {
  constructor(readonly count: number) {
    super()
    Object.freeze(this)
  }

  protected override sameValue(other: this) {
    return this.count === other.count
  }
}

class Batch extends AggregateRoot {
  constructor(readonly capacity: Capacity, id: EntityId) {
    super(id)
    Object.freeze(this)
  }
}

const original = new Batch(new Capacity(4), new EntityId("batch-1"))
const updated = new Batch(new Capacity(8), original.id)
console.log(original.equals(updated)) // true
console.log(original.capacity.equals(updated.capacity)) // false
```

## Domain modeling

- [EntityId](spec/domain/v1/entity-id.md) generates a string ID when omitted.
  It preserves supplied strings, including empty strings and exact Unicode
  spellings, and integers within ±9,007,199,254,740,991. Store `id.value` to
  distinguish `7` from `"7"`. Swift uses a tagged value and a throwing integer
  initializer. TypeScript uses a frozen class with a string or number value.
- [Entity](spec/domain/v1/entity.md) compares concrete type and immutable ID.
  Use Swift `==` or TypeScript `equals`. In TypeScript, `===` on objects
  compares references.
- [AggregateRoot](spec/domain/v1/aggregate-root.md) identifies the entry
  point for changes to a group of entities. Enforce invariants on the concrete
  root before creating a snapshot. Protect child objects as well as collections.
- [ValueObject](spec/domain/v1/value-object.md) compares every defining
  property. Swift can synthesize equality for immutable structs. TypeScript
  checks the concrete type before calling your `sameValue` method.
- Define [repository](spec/domain/v1/repository.md) operations and
  [domain services](spec/domain/v1/domain-service.md) in the context that
  owns them. Their signatures follow business needs. BoundedKit leaves
  storage implementations and service composition to you.

## Application operations

A [use case](spec/application/v1/use-case.md) accepts a typed request and
returns an asynchronous [Result](spec/domain/v1/result.md). Use `Void` in
Swift or `void` in TypeScript for absent input or output. The factories
`ok(value)`, `ok()` and `fail(error)` express success with a payload, completion
and rejection. Swift extends its standard `Result`, so `map`, `get()` and
pattern matching still work. In TypeScript, narrow the union with `isFailure`
or `isSuccess`.

An ordinary record with `name` and `message` fields can be a success payload.
Pass an actual error to `fail` to preserve the original error.

Append the matching snippet to the quick start and run the same command
again. The use case accepts a capacity of eight and rejects a negative
request. Both programs print `8` followed by `Negative capacity`.

### Swift

```swift
struct Nonnegative: Validator {
  func validate(_ input: Int) -> Result<Void, UseCaseError> {
    input >= 0 ? .ok() : .fail(UseCaseError("Negative capacity"))
  }
}

struct MakeCapacity: UseCase {
  func execute(_ input: Int) async -> Result<Capacity, UseCaseError> {
    Nonnegative().validate(input).map { Capacity(count: input) }
  }
}

for input in [8, -1] {
  switch await MakeCapacity().execute(input) {
  case .success(let capacity): print(capacity.count)
  case .failure(let error): print(error.message)
  }
}
```

### TypeScript

```ts
import { Result, type UseCase, UseCaseError, type Validator } from "@andireuter/boundedkit"

const nonnegative: Validator<number> = {
  validate: (input) =>
    input >= 0 ? Result.ok() : Result.fail(new UseCaseError("Negative capacity")),
}

const makeCapacity: UseCase<number, Capacity> = {
  async execute(input) {
    const checked = nonnegative.validate(input)
    if (checked.isFailure) return checked
    return Result.ok(new Capacity(input))
  },
}

for (const input of [8, -1]) {
  const result = await makeCapacity.execute(input)
  console.log(result.isSuccess ? result.value.count : result.error.message)
}
```

### Validation and mapping

Combine synchronous [validators](spec/application/v1/validator.md) with
[ValidationDecorator](spec/application/v1/validation-decorator.md). It runs
rules in registration order and returns the first failure unchanged.
The decorator's input and failure types stay fixed. Pass it as a
`Validator` to callers that only need to run checks. Choose
[UseCaseError](spec/application/v1/use-case-error.md) for a message or define
a more specific error.

At the infrastructure boundary, implement [Mapper](spec/infrastructure/v1/mapper.md).
Use `toDomain` to validate and restore a record, and `toRepresentation` to
project a valid model. The [integration contract](spec/application/v1/batch-integration.md)
shows which failures should prevent a read or a write.

## Runnable examples

The standalone [Swift example](skills/boundedkit-swift/assets/templates/Sources/Example/Demo.swift)
and [Bun example](skills/boundedkit-bun/assets/templates/src/demo.ts)
combine the layers. After installing the development dependencies, run
`scripts/run-examples.sh` from the repository root. The script copies
the templates into temporary projects, builds them and runs each demo.
This command requires Swift 6 and Bun.

## Codex skills

Use [boundedkit](skills/boundedkit/SKILL.md) for shared modeling guidance,
[boundedkit-swift](skills/boundedkit-swift/SKILL.md) for Swift integration
and [boundedkit-bun](skills/boundedkit-bun/SKILL.md) for TypeScript integration.
To install the skills locally, run the following from the repository root.
Existing installations are left intact. The links point to this checkout.

```sh
destination="${CODEX_HOME:-$HOME/.codex}/skills"
mkdir -p "$destination"
for skill in boundedkit boundedkit-swift boundedkit-bun; do
  if [ ! -e "$destination/$skill" ] && [ ! -L "$destination/$skill" ]; then
    ln -s "$PWD/skills/$skill" "$destination/$skill"
  fi
done
```

In a consumer project, request the shared skill and the matching language
skill together. For example, ask Codex to “Use `$boundedkit` and
`$boundedkit-swift` to implement a capacity change that preserves the batch
ID and rejects negative input.” For TypeScript, use `$boundedkit-bun` in
place of `$boundedkit-swift`.

## Development and parity

Use Bun 1.5.0 and Swift 6. DocC validation uses Xcode. The packed module
consumer check also uses Node.js. From the repository root run

```sh
(cd bun && bun install --frozen-lockfile && bun run verify)
swift build
swift test
swift format lint --strict --recursive Package.swift swift scripts/consumers
scripts/check-docs.sh
bun scripts/parity.ts
scripts/check-consumers.sh
scripts/run-examples.sh --build-only
```

Each feature starts with a [versioned contract](spec/README.md). Both native
suites read the same YAML cases. The parity check compares each suite's
completed case IDs with the contract and fails on omissions, duplicates
or unexpected cases. The [matrix](.codex/parity.md) links each contract
to its implementations and fixtures.

## Contributing

For contributions, read [AGENTS.md](AGENTS.md). Propose a focused contract
change with shared cases, implement TypeScript and Swift, run
[verification](.codex/testing.md) and update the matrix and public docs.
Explain intentional differences in the pull request. Keep build artifacts
out of Git.

Use [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/)
for merges into `main`. Release Please uses them to prepare the next
[release pull request](docs/releases.md).

## License

[MIT](LICENSE).
