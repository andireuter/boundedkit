---
name: boundedkit-bun
description: Integrate @andireuter/boundedkit into a strict TypeScript project with Bun, implement or test its domain types and use cases, or adapt the standalone Bun example.
---

# BoundedKit for Bun

Use the shared `boundedkit` skill for modeling decisions. Inspect
`package.json`, TypeScript settings and existing domain boundaries.
Respect the project's existing version. If the dependency is missing,
run `bun add @andireuter/boundedkit` in the consumer project. Bun installs
from [npmjs.com](https://www.npmjs.com/package/@andireuter/boundedkit)
by default without authentication. No checkout or registry setup is needed.
If Bun requests GitHub credentials, check for an existing `@andireuter`
registry override before changing any configuration.

Import values and explicit types from the single ESM entry point
`@andireuter/boundedkit`.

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

From this skill directory, copy the example to a new directory and run it
with the public package.

```sh
scripts/copy_templates.sh /path/to/bun-example
cd /path/to/bun-example
bun add @andireuter/boundedkit
bun src/demo.ts
```

Start with [the use case](assets/templates/src/application.ts)
and [the mapping adapter](assets/templates/src/infrastructure.ts). Adapt only
the parts needed by the consumer. The helper refuses an existing directory.
