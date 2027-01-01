# UseCase v1

A use case accepts a specified input and asynchronously produces one
[Result](../../domain/v1/result.md) with a specified success and failure
type. Outputs may be scalars, aggregates, values or void. Use an explicit
unit input when no data is needed. A required request cannot be omitted.
Represent expected failures in the result. The host chooses how to handle
unexpected exceptions, cancellation and dependency lifetimes.

The `execute` probe awaits a typed request, doubles its nonnegative
`input` and compares with `output`. A negative input must preserve the
provided `failure` message. The `complete` probe awaits an operation with
no input or payload and verifies it runs exactly once.

## Required cases

| Case | Behavior |
| --- | --- |
| `application.v1.use-case.scalar` | Return a non-aggregate value |
| `application.v1.use-case.zero` | Preserve a zero input and output |
| `application.v1.use-case.rejected` | Return a typed rejection |
| `application.v1.use-case.unit` | Await one input-free command |
