# Result v1

An operation has exactly one outcome. A success carries its declared
value, or a unit value for an operation with no payload. A failure carries
the original error and no success value. The outcome cannot change after
construction. Matching the outcome identifies which payload is available.

Use `ok(value)` to preserve a value, including zero, false or empty text.
An ordinary record with `name` and `message` fields is a valid payload.
Those field names alone do not turn a record into an error.
Use `ok()` only for success without a payload. Use `fail(error)` for a
failure. Passing an error to the success factory, passing a data record
to the failure factory or omitting the error is a programming mistake.
These are outside the contract for recoverable business failures.

## Fixture operations

- `ok` creates a success and reads back the supplied `value` with its kind.
- `complete` creates a successful operation without a return value.
- `fail` creates an error for the specified `reason`, then verifies the
  failure carries that very error without translation.

## Required cases

| Case | Behavior |
| --- | --- |
| `domain.v1.result.size` | Return an integer |
| `domain.v1.result.zero` | Preserve a zero size |
| `domain.v1.result.false` | Preserve a negative answer |
| `domain.v1.result.empty` | Preserve an empty string |
| `domain.v1.result.record` | Preserve an ordinary record with name and message fields |
| `domain.v1.result.void` | Succeed without a payload |
| `domain.v1.result.failure` | Return the original error |
