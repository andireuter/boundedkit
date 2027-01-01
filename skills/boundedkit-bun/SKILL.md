---
name: boundedkit-bun
description: Integrate @andireuter/boundedkit into a strict TypeScript project with Bun, implement or test its domain types and use cases, or adapt the standalone Bun example.
---

# BoundedKit for Bun

Use the shared `boundedkit` skill for modeling decisions. Inspect
`package.json`, TypeScript settings and existing domain boundaries.
Import values and explicit types from the single ESM entry point
`@andireuter/boundedkit`. Use the version selected by the project.
For a local checkout, run `bun install --frozen-lockfile`, `bun run build`
and `bun pm pack` inside its `bun/` directory. From the consumer, run
`bun add` with the path to the archive. Keep the archive available for
future installs.

- Extend Entity or AggregateRoot, call `super(id)` and declare named
  properties. Keep the underlying `id.value` when mapping to a record.
  `id.toString()` is a method. Use `equals` for domain comparisons.
- Implement `protected override sameValue(other: this)` in ValueObject
  subclasses. Use readonly data, copy incoming arrays and protect mutable
  children. Object.freeze is shallow.
- Implement `UseCase<Input, Output, Failure>` with asynchronous `execute`.
  Use `void` for absent input or output. Narrow Result using `isFailure`
  before reading `error` or `value`. Return `Result.ok()` for void success.
- Register synchronous `Validator<Input, Failure>` rules through
  `new ValidationDecorator<Input, Failure>().add(rule)`. Return the first
  failed result directly. Use `UseCaseError` or a context-specific Error.
- Implement `Mapper<Model, RecordType, Failure>` with `toDomain` returning
  a Result and `toRepresentation` returning the record. Check nested IDs.
- Use bun:test and the project's type checker. Check both outcomes and
  ensure validation failure makes no repository calls.

## Optional example

From this skill directory, use a new directory beside the checkout.
Build the package first. The command below uses its current version.

```sh
scripts/copy_templates.sh /path/to/bun-example
cd /path/to/bun-example
archive=$(cd ../boundedkit/bun && bun pm pack --quiet)
bun add "../boundedkit/bun/$archive"
bun src/demo.ts
```

Start with [the use case](assets/templates/src/application.ts)
and [the mapping adapter](assets/templates/src/infrastructure.ts). Adapt only
the parts needed by the consumer. The helper refuses an existing directory.
