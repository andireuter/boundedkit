# @andireuter/boundedkit

BoundedKit is a Domain-Driven Design toolkit for Swift and TypeScript with Bun.
This package provides the TypeScript implementation with one ES2022 module
entry point, bundled declarations and zero production dependencies.

## Install from npm

Run this in your Bun project. Bun uses
[npmjs.com](https://www.npmjs.com/package/@andireuter/boundedkit) by default.
No account, token or checkout is required.

```sh
bun add @andireuter/boundedkit
```

If Bun asks for GitHub credentials, check whether `.npmrc` maps
`@andireuter` to GitHub Packages. Remove that scope mapping to use npmjs.com.

## Model identity and values

```ts
import { EntityId } from "@andireuter/boundedkit"

const batchId = new EntityId("batch-1")
const restored = new EntityId(batchId.value)
console.log(batchId.equals(restored)) // true
```

Omit the constructor argument to generate an ID. Persist the original
string or safe integer from `id.value` to keep zero, empty strings and
numeric keys distinct. Use `id.toString()` for display.

Extend `Entity` or `AggregateRoot` with named domain fields. Pass the original
ID to `super(id)` when restoring a snapshot. Equality checks the concrete
prototype and ID. Extend `ValueObject` and implement
`protected override sameValue(other: this)` using all defining components.
Keep nested data immutable and use `equals` for nested domain values.

## Handle outcomes and validation

Use `Result.ok(value)` for a success, `Result.ok()` for void completion and
`Result.fail(error)` for a failure. Check `isSuccess` or `isFailure` to narrow
`Result<T, E>` to the corresponding payload. Each outcome is frozen.
The caller owns the payload and its immutability.

Use `Result.ok({ name: "status", message: "Ready" })` for plain data.
Use `Result.fail(new Error("Unavailable"))` for an error. TypeScript uses
structural typing, so a record explicitly typed as `Error` can still pass
the compiler. The factories check `instanceof Error` at runtime.

Implement `UseCase<Input, Output, Failure>` with asynchronous `execute`.
Compose synchronous `Validator` rules using `ValidationDecorator` to return
the first rejection. A mutable decorator is invariant in both type
parameters. Expose it as a `Validator` when callers only need to run checks.
Use `UseCaseError` for a message or supply a specific error type.

```ts
import {
  Result,
  UseCaseError,
  ValidationDecorator,
} from "@andireuter/boundedkit"

const checks = new ValidationDecorator<number>().add({
  validate: (count) =>
    count >= 0
      ? Result.ok()
      : Result.fail(new UseCaseError("Negative capacity")),
})

const result = checks.validate(-1)
if (result.isFailure) console.log(result.error.message) // Negative capacity
```

## Map records

Implement `Mapper<Model, RecordType, Failure>`. Return a typed result from
`toDomain(record)` and the external record from `toRepresentation(model)`.
Both methods are synchronous. Keep storage access in a separate adapter.

See the [repository](https://github.com/andireuter/boundedkit) for the
shared specification, examples, Swift package and API guide. MIT licensed.
