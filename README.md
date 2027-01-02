# BoundedKit

BoundedKit is a Domain-Driven Design toolkit for Swift, TypeScript with Bun
and Go. The libraries implement the same [behavioral specifications](spec/README.md)
independently and have zero production dependencies.

Model a bounded context in its own language. Give entities stable identities,
put invariants on aggregate roots and compose application operations from
typed rules. Your application chooses its lifecycle, dependency injection,
storage and transport.

All three libraries share one [release version](docs/releases.md).
See the [API guide](docs/api.md), [implementation status](.codex/implementation.md)
and [feature matrix](.codex/parity.md).

## Installation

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

Run this in your Bun project or in a new directory named `bun-example`.
Bun installs the public package from
[npmjs.com](https://www.npmjs.com/package/@andireuter/boundedkit) by default.
No account, token or checkout is required.

```sh
bun add @andireuter/boundedkit
```

If Bun asks for GitHub credentials, check whether `.npmrc` maps
`@andireuter` to GitHub Packages. Remove that scope mapping to use npmjs.com.

The [package](bun/README.md) exports ES2022 modules and TypeScript
declarations through one entry point. Node.js consumers can use ESM too.
CommonJS callers can use `await import("@andireuter/boundedkit")` in an
async function. Both paths resolve to the same constructors.

### Go 1.26

The [Go module](go.mod) uses only the standard library. To install the
first tagged Go release in an existing module, run

```sh
go get github.com/andireuter/boundedkit@v1.1.0
```

Use `@latest` for the latest release. To try a local checkout, create a
directory named `go-example` beside `boundedkit` and run these commands
inside it. The local replacement belongs in the consumer project.

```sh
go mod init example.com/quickstart
go mod edit -replace=github.com/andireuter/boundedkit=../boundedkit
go mod edit -require=github.com/andireuter/boundedkit@v0.0.0
```

In both cases, import `bk "github.com/andireuter/boundedkit"`. The
[root package](boundedkit.go) exposes the [implementation in `go/`](go/).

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

Save this as `main.ts` in the Bun project where you installed BoundedKit
and run `bun main.ts` there.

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

### Go

Save this as `main.go` in `go-example` and run `go run .`. A private alias
for `bk.Root` promotes its `ID()` method while keeping the field private.

```go
package main

import (
	"fmt"

	bk "github.com/andireuter/boundedkit"
)

type root = bk.Root
type capacity struct{ count int }
type batch struct {
	root
	capacity capacity
}

func main() {
	id, err := bk.StringID("batch-1")
	if err != nil {
		panic(err)
	}
	original := batch{bk.NewRoot(id), capacity{4}}
	updated := batch{original.root, capacity{8}}
	fmt.Println(bk.SameEntity(original, updated))      // true
	fmt.Println(original.capacity == updated.capacity) // false
}
```

## Domain modeling

- [EntityId](spec/domain/v1/entity-id.md) generates a string ID when omitted.
  It preserves supplied strings, including empty strings and exact Unicode
  spellings, and integers within ±9,007,199,254,740,991. Store `id.value` in
  Swift and TypeScript to distinguish `7` from `"7"`. In Go, generate with
  `bk.NewEntityID()`, restore with `bk.StringID` or `bk.IntegerID`, and check
  `id.Integer()`. If the second return value is true, store the integer.
  Otherwise store `id.String()`.
- [Entity](spec/domain/v1/entity.md) compares concrete type and immutable ID.
  Use Swift `==`, TypeScript `equals` or Go `bk.SameEntity`. In TypeScript,
  `===` on objects compares references.
- [AggregateRoot](spec/domain/v1/aggregate-root.md) identifies the entry
  point for changes to a group of entities. Enforce invariants on the concrete
  root before creating a snapshot. Protect child objects as well as collections.
- [ValueObject](spec/domain/v1/value-object.md) compares every defining
  property. Swift can synthesize equality for immutable structs. TypeScript
  checks the concrete type before calling your `sameValue` method. In Go,
  use `==` for comparable values or `bk.SameValue` with a typed `Equal` method.
- Define [repository](spec/domain/v1/repository.md) operations and
  [domain services](spec/domain/v1/domain-service.md) in the context that
  owns them. Their signatures follow business needs. BoundedKit leaves
  storage implementations and service composition to you.

## Application operations

A [use case](spec/application/v1/use-case.md) accepts a typed request and
returns a [Result](spec/domain/v1/result.md). Swift and TypeScript execute
asynchronously. Use `Void` in Swift or `void` in TypeScript for absent input
or output. The factories `ok(value)`, `ok()` and `fail(error)` express success
with a payload, completion and rejection. Swift extends its standard
`Result`, so `map`, `get()` and
pattern matching still work. In TypeScript, narrow the union with `isFailure`
or `isSuccess`. In Go, `Execute(ctx, input)` runs in the caller's goroutine.
Use `bk.Unit{}` for absent input and `bk.Complete` for absent output.

An ordinary record with `name` and `message` fields can be a success payload.
Pass an actual error to `fail` to preserve the original error.

Append the matching Swift or TypeScript snippet to the quick start, or follow
the Go instructions below. Run the same command again. The use case accepts
a capacity of eight and rejects a negative request. Each program prints
`8` followed by `Negative capacity` after the two comparisons.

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

### Go

Save this as `capacity.go` beside `main.go` and call `showCapacity()` at
the end of `main`.

```go
package main

import (
	"context"
	"fmt"

	bk "github.com/andireuter/boundedkit"
)

type makeCapacity struct{}

func (makeCapacity) Execute(_ context.Context, n int) bk.Result[capacity, bk.UseCaseError] {
	if n < 0 {
		return bk.Fail[capacity](bk.UseCaseError("Negative capacity"))
	}
	return bk.OK[bk.UseCaseError](capacity{n})
}

func showCapacity() {
	var op bk.UseCase[int, capacity, bk.UseCaseError] = makeCapacity{}
	for _, n := range []int{8, -1} {
		result := op.Execute(context.Background(), n)
		if err, failed := result.Failure(); failed {
			fmt.Println(err)
			continue
		}
		value, _ := result.Value()
		fmt.Println(value.count)
	}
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
project a valid model. Go exports `ToDomain` and `ToRepresentation`.
The [integration contract](spec/application/v1/batch-integration.md)
shows which failures should prevent a read or a write.

## Runnable examples

The [Swift](skills/boundedkit-swift/assets/templates/Sources/Example/Demo.swift),
[Bun](skills/boundedkit-bun/assets/templates/src/demo.ts) and
[Go](skills/boundedkit-go/assets/templates/main.go) examples register two
plays, close the possession, reject another play and restore the saved events.
With Swift 6, Bun and Go 1.26 or later installed, run `scripts/run-examples.sh`
from the repository root after installing the development dependencies.
The script builds and runs temporary copies. Pass `--build-only` to skip execution.

The Go demo has its own module. Run it from the checkout with
`GOWORK=off go run -C skills/boundedkit-go/assets/templates .`.
This leaves any parent workspace unchanged. To try changes in a separate
project, choose a new directory and run the following from the root.

```sh
skills/boundedkit-go/scripts/copy_templates.sh ../go-demo
GOWORK=off go test -C ../go-demo -race ./...
GOWORK=off go run -C ../go-demo .
```

The copy includes the example's regression tests. From the repository root,
run [`scripts/check-go-skill.sh`](scripts/check-go-skill.sh) to check the
documented setup, copy helper and demo with Bash and Go. This runs the tests
in a fresh copy. The root module's `go test ./...` skips nested modules.

The [Go package consumer](scripts/consumers/go/main.go) also demonstrates
the smaller capacity example. Run it with `GOWORK=off go run -C scripts/consumers/go .`.

## Codex skills

The repository includes all nine [Google Go skills](.agents/skills) for
contributors. See [AGENTS.md](AGENTS.md#go-skills) for their source and
license. Codex discovers them in this checkout.

Use [boundedkit](skills/boundedkit/SKILL.md) for shared modeling guidance,
[boundedkit-swift](skills/boundedkit-swift/SKILL.md) for Swift,
[boundedkit-bun](skills/boundedkit-bun/SKILL.md) for TypeScript and
[boundedkit-go](skills/boundedkit-go/SKILL.md) for Go.
To install the skills locally, run the following from the repository root.
Existing installations are left intact. The links point to this checkout.

```sh
destination="${CODEX_HOME:-$HOME/.codex}/skills"
mkdir -p "$destination"
for skill in boundedkit boundedkit-swift boundedkit-bun boundedkit-go; do
  if [ ! -e "$destination/$skill" ] && [ ! -L "$destination/$skill" ]; then
    ln -s "$PWD/skills/$skill" "$destination/$skill"
  fi
done
```

In a consumer project, request the shared skill and the matching language
skill together. For example, ask Codex to “Use `$boundedkit` and
`$boundedkit-swift` to implement a capacity change that preserves the batch
ID and rejects negative input.” For TypeScript, use `$boundedkit-bun`.
For Go, use `$boundedkit-go`.

## Development and parity

Use Bun 1.5.0, Swift 6 and Go 1.26 or later. DocC validation uses Xcode.
The release tag check uses Git and jq with a temporary local remote.
The packed module consumer check also uses Node.js. From the repository root run

```sh
(cd bun && bun install --frozen-lockfile && bun run verify)
swift build
swift test
swift format lint --strict --recursive Package.swift swift scripts/consumers
scripts/check-docs.sh
go mod tidy -diff
go vet ./...
go test -race ./...
scripts/check-go-skill.sh
scripts/check-go-tag.sh
bun scripts/parity.ts
scripts/check-consumers.sh
scripts/run-examples.sh --build-only
```

Each feature starts with a [versioned contract](spec/README.md). All three native
suites read the same YAML cases. The parity check compares each suite's
completed case IDs with the contract and fails on omissions, duplicates
or unexpected cases. The [matrix](.codex/parity.md) links each contract
to its implementations and fixtures.

### Test an unpublished Bun build

To try local changes in a consumer project beside the `boundedkit` checkout,
run these commands from that project. Keep the archive for subsequent installs.

```sh
(cd ../boundedkit/bun && bun install --frozen-lockfile && bun run build)
archive=$(cd ../boundedkit/bun && bun pm pack --quiet)
bun add "../boundedkit/bun/$archive"
```

## Contributing

For contributions, read [AGENTS.md](AGENTS.md). Propose a focused contract
change with shared cases, implement TypeScript, Swift and Go, run
[verification](.codex/testing.md) and update the matrix and public docs.
Explain intentional differences in the pull request. Keep build artifacts
out of Git.

Use [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/)
for merges into `main`. Release Please uses them to prepare the next
[release pull request](docs/releases.md).

## License

[MIT](LICENSE).
