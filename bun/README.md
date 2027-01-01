# @andireuter/boundedkit

Lightweight Domain-Driven Design building blocks for TypeScript with Bun.
The ES2022 package has one ESM entry point, bundled declarations and zero
production dependencies.

## Install from npm

The public [npm package](https://www.npmjs.com/package/@andireuter/boundedkit)
requires no authentication. Run this in your Bun project.

```sh
bun add @andireuter/boundedkit
```

If `.npmrc` maps `@andireuter` to GitHub Packages, remove that mapping
to use the default npm registry.

## Install from GitHub Packages

GitHub's [npm registry](https://docs.github.com/en/packages/working-with-a-github-packages-registry/working-with-the-npm-registry#authenticating-to-github-packages)
requires authentication even for public packages. For a published
release, add these lines to your consumer project's
[`.npmrc`](https://bun.com/docs/pm/npmrc).

```ini
@andireuter:registry=https://npm.pkg.github.com
//npm.pkg.github.com/:_authToken=${NODE_AUTH_TOKEN}
```

Set `NODE_AUTH_TOKEN` in your shell or secret manager to a GitHub personal
access token (classic) with `read:packages`. Keep the token out of Git.

```sh
bun add @andireuter/boundedkit
```

## Install from a checkout

From a project beside the `boundedkit` checkout, build the local archive
and add it with Bun 1.5.0. Keep the archive for future installs.

```sh
(cd ../boundedkit/bun && bun install --frozen-lockfile && bun run build)
archive=$(cd ../boundedkit/bun && bun pm pack --quiet)
bun add "../boundedkit/bun/$archive"
```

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
