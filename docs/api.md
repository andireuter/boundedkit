# BoundedKit v1 API guide

Start with the [installation and quick starts](../README.md). Swift clients
use `import BoundedKit`. In a Bun project, run `bun add @andireuter/boundedkit`
to install from [npmjs.com](https://www.npmjs.com/package/@andireuter/boundedkit)
without authentication. Import TypeScript values and types from
`@andireuter/boundedkit`. Each row links to the shared behavior and its
required cases.

## Model identity and state

| Operation | Swift | TypeScript |
| --- | --- | --- |
| Create an [EntityId](../spec/domain/v1/entity-id.md) | `EntityId()` | `new EntityId()` |
| Restore a string or integer | `EntityId("7")` or `try EntityId(7)` | `new EntityId("7")` or `new EntityId(7)` |
| Persist an ID | Switch on `id.value` for `.string` or `.integer` | Store the string or number in `id.value` |
| Compare [Entity](../spec/domain/v1/entity.md) instances | `left == right` | `left.equals(right)` |
| Restore an [AggregateRoot](../spec/domain/v1/aggregate-root.md) | Initialize stored properties, then call `super.init(id: id)` | Call `super(id)`, then initialize the root's state |
| Define a [ValueObject](../spec/domain/v1/value-object.md) | Conform an immutable struct to `ValueObject` and use `Equatable` | Extend `ValueObject` and implement `protected override sameValue(other: this)` |

Use `description` or `toString()` for display. Numeric `7` and string `"7"`
display identically and identify different entities. Both libraries preserve
zero, empty strings and exact Unicode spellings. The shared integer range
is ±9,007,199,254,740,991. Swift throws `EntityId.ValidationError.integerOutOfRange`
outside it. TypeScript throws `RangeError` for unsafe or nonintegral numbers
and `TypeError` for unsupported kinds or malformed Unicode.

Entity equality checks concrete type and ID. A changed snapshot can compare
equal to its original. Check the changed fields separately. A value object's
equality includes its concrete type and every defining component. Protect
nested values and collections when returning a snapshot.

## Return an outcome

| [Result](../spec/domain/v1/result.md) | Swift | TypeScript |
| --- | --- | --- |
| Declare an outcome | `Result<Output, Failure>` | `Result<Output, Failure>` |
| Return a value | `.ok(value)` | `Result.ok(value)` |
| Complete a command | `.ok()` for `Void` | `Result.ok()` for `void` |
| Reject an operation | `.fail(error)` | `Result.fail(error)` |
| Read the outcome | Switch on `.success` and `.failure`, or use `try result.get()` | Check `isFailure` before reading `error` or `value` |

Swift adds factories to the standard result type. TypeScript freezes the
outcome container. The payload retains its own mutability. Plain data
with `name` and `message` fields can be a success. Pass actual errors to
the failure factory. Passing an error to the success factory violates a
Swift precondition and throws a TypeScript `TypeError`.

## Coordinate an operation

| Contract | Swift | TypeScript |
| --- | --- | --- |
| [UseCase](../spec/application/v1/use-case.md) | `execute(_:)` is async and returns `Result<Output, Failure>` | `execute(input)` returns `Promise<Result<Output, Failure>>` |
| [UseCaseError](../spec/application/v1/use-case-error.md) | `UseCaseError(message)` is a `LocalizedError` with a `message` | `new UseCaseError(message)` extends `Error` |
| [Validator](../spec/application/v1/validator.md) | `validate(_:)` returns `Result<Void, Failure>` | `validate(input)` returns `Result<void, Failure>` |
| [ValidationDecorator](../spec/application/v1/validation-decorator.md) | `ValidationDecorator<Input, Failure>().add(validator: rule)` | `new ValidationDecorator<Input, Failure>().add(rule)` |
| [Mapper](../spec/infrastructure/v1/mapper.md) | `toDomain(_:)` returns a result and `toRepresentation(_:)` returns the record | `toDomain(record)` returns a result and `toRepresentation(model)` returns the record |

Choose input and output independently. An input-free use case takes
`Void` in Swift or `void` in TypeScript. Call it with `await operation.execute()`.
Both use cases and validators default to `UseCaseError`. A concrete error
type lets callers distinguish expected reasons for rejection.

Validators run synchronously. An empty decorator succeeds. Each call runs
the rules registered at its start, including duplicates, in insertion
order. The first rejection stops validation and preserves the error.

Keep the two mapping directions synchronous. Restore IDs for the root and
its children. Put reads and writes in a context-specific
[repository](../spec/domain/v1/repository.md) and calculations spanning
objects in a [domain service](../spec/domain/v1/domain-service.md).
The [integration contract](../spec/application/v1/batch-integration.md)
shows which failures stop a lookup or a save.
