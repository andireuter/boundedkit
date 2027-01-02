# BoundedKit v1 API guide

Start with the [installation and quick starts](../README.md). Swift clients
use `import BoundedKit`. In a Bun project, run `bun add @andireuter/boundedkit`
to install from [npmjs.com](https://www.npmjs.com/package/@andireuter/boundedkit)
without authentication. Import TypeScript values and types from
`@andireuter/boundedkit`. Each row links to the shared behavior and its
required cases. The Go examples use the import alias
`bk "github.com/andireuter/boundedkit"`. The [root package](../boundedkit.go)
exposes the types defined in [`go/`](../go/) through aliases. From a
checkout, use `go doc .` for the public entry points and, for example,
`go doc ./go EntityID.Integer` for method documentation. Reflection reports
the defining package path for aliased types.

## Model identity and state

| Operation | Swift | TypeScript | Go |
| --- | --- | --- | --- |
| Create an [EntityId](../spec/domain/v1/entity-id.md) | `EntityId()` | `new EntityId()` | `bk.NewEntityID()` |
| Restore a string or integer | `EntityId("7")` or `try EntityId(7)` | `new EntityId("7")` or `new EntityId(7)` | `bk.StringID("7")` or `bk.IntegerID(7)` returns an ID and error |
| Persist an ID | Switch on `id.value` for `.string` or `.integer` | Store the string or number in `id.value` | Store `n` if `n, ok := id.Integer()` succeeds, otherwise `id.String()` |
| Compare [Entity](../spec/domain/v1/entity.md) instances | `left == right` | `left.equals(right)` | `bk.SameEntity(left, right)` |
| Restore an [AggregateRoot](../spec/domain/v1/aggregate-root.md) | Initialize stored properties, then call `super.init(id: id)` | Call `super(id)`, then initialize the root's state | Embed `bk.Root` and initialize with `bk.NewRoot(id)` |
| Define a [ValueObject](../spec/domain/v1/value-object.md) | Conform an immutable struct to `ValueObject` and use `Equatable` | Extend `ValueObject` and implement `protected override sameValue(other: this)` | Use `==` for comparable types or implement `Equal(T) bool` and call `bk.SameValue` |

Use `description`, `toString()` or `String()` for display. Numeric `7` and string `"7"`
display identically and identify different entities. All three libraries preserve
zero, empty strings and exact Unicode spellings. The shared integer range
is ±9,007,199,254,740,991. Swift throws `EntityId.ValidationError.integerOutOfRange`
outside it. TypeScript throws `RangeError` for unsafe or nonintegral numbers
and `TypeError` for unsupported kinds or malformed Unicode. Go returns
`bk.ErrIDOutOfRange` or `bk.ErrInvalidUTF8` for invalid input. Its comparable
`EntityID` can be a map key. The zero value represents the empty string ID.

Entity equality checks concrete type and ID. A changed snapshot can compare
equal to its original. Check the changed fields separately. A value object's
equality includes its concrete type and every defining component. Protect
nested values and collections when returning a snapshot.

A Go entity implements `ID() bk.EntityID`. Compare models in a consistent
form because `T` and `*T` are distinct concrete types. Embed a private type
alias for `bk.Root` in the aggregate to satisfy `bk.AggregateRoot` without
exposing a replaceable field. Ordinary child entities lack the root method.

## Return an outcome

| [Result](../spec/domain/v1/result.md) | Swift | TypeScript | Go |
| --- | --- | --- | --- |
| Declare an outcome | `Result<Output, Failure>` | `Result<Output, Failure>` | `bk.Result[Output, Failure]` |
| Return a value | `.ok(value)` | `Result.ok(value)` | `bk.OK[Failure](value)` |
| Complete a command | `.ok()` for `Void` | `Result.ok()` for `void` | `bk.Complete[Failure]()` for `bk.Unit` |
| Reject an operation | `.fail(error)` | `Result.fail(error)` | `bk.Fail[Output](err)` |
| Read the outcome | Switch on `.success` and `.failure`, or use `try result.get()` | Check `isFailure` before reading `error` or `value` | `value, ok := result.Value()` or `err, failed := result.Failure()` |

Swift adds factories to the standard result type. TypeScript freezes the
outcome container. The payload retains its own mutability. Plain data
with `name` and `message` fields can be a success. Pass actual errors to
the failure factory. Passing an error to the success factory violates a
Swift precondition, throws a TypeScript `TypeError` or panics in Go.

Go infers the payload type for `OK` and the error type for `Fail`. Supply
the other type explicitly. For example, `bk.Fail[int, error](err)` widens
a concrete error into an `error` result. A nil failure, including a typed
nil pointer, panics. `OK` also panics if the payload is a nil interface
declared as `error` or an interface embedding `error`. A nil data pointer
is a valid success. The zero result succeeds with the zero value of its
payload type. Always use the returned boolean to distinguish outcomes.

## Coordinate an operation

| Contract | Swift | TypeScript | Go |
| --- | --- | --- | --- |
| [UseCase](../spec/application/v1/use-case.md) | `execute(_:)` is async and returns `Result<Output, Failure>` | `execute(input)` returns `Promise<Result<Output, Failure>>` | `Execute(ctx, input)` returns `bk.Result[Output, Failure]` |
| [UseCaseError](../spec/application/v1/use-case-error.md) | `UseCaseError(message)` is a `LocalizedError` with a `message` | `new UseCaseError(message)` extends `Error` | `bk.UseCaseError(message)` implements `error` |
| [Validator](../spec/application/v1/validator.md) | `validate(_:)` returns `Result<Void, Failure>` | `validate(input)` returns `Result<void, Failure>` | `Validate(input)` returns `bk.Result[bk.Unit, Failure]` |
| [ValidationDecorator](../spec/application/v1/validation-decorator.md) | `ValidationDecorator<Input, Failure>().add(validator: rule)` | `new ValidationDecorator<Input, Failure>().add(rule)` | `var rules bk.ValidationDecorator[Input, Failure]` then `rules.Add(rule)` |
| [Mapper](../spec/infrastructure/v1/mapper.md) | `toDomain(_:)` returns a result and `toRepresentation(_:)` returns the record | `toDomain(record)` returns a result and `toRepresentation(model)` returns the record | `ToDomain(record)` returns a result and `ToRepresentation(model)` returns the record |

Choose input and output independently. An input-free use case takes
`Void` in Swift or `void` in TypeScript. Call it with `await operation.execute()`.
In Swift and TypeScript, use cases and validators default to `UseCaseError`.
Go requires an explicit failure type and uses `bk.Unit{}` for absent input.
Go operations run to completion in the calling goroutine. Pass the caller's
`context.Context` through to blocking dependencies and let the host decide
when to start a goroutine and how to handle cancellation.

Validators run synchronously. An empty decorator succeeds. Each call runs
the rules registered at its start, including duplicates, in insertion
order. The first rejection stops validation and preserves the error.
In Go, adapt a function with `bk.ValidatorFunc[Input, Failure]`. Passing
a nil validator to `Add` panics before it changes the rules. A value copy
keeps the existing validators and can add its own rules. Pass a pointer
to share new registrations. Keep the decorator and its copies in one
goroutine. See the [standalone consumer](../scripts/consumers/go/main.go)
for a complete example.

Keep the two mapping directions synchronous. Restore IDs for the root and
its children. Put reads and writes in a context-specific
[repository](../spec/domain/v1/repository.md) and calculations spanning
objects in a [domain service](../spec/domain/v1/domain-service.md).
The [integration contract](../spec/application/v1/batch-integration.md)
shows which failures stop a lookup or a save.
