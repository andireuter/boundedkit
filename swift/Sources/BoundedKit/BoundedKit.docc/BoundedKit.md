# ``BoundedKit``

Model identity, aggregate boundaries, immutable values and typed operations.

## Overview

Create a new ``EntityId`` when a batch starts. Restore the original kind
and value when loading a saved batch.

```swift
import BoundedKit

let batchID = EntityId("batch-1")
let restored: EntityId
switch batchID.value {
case .string(let key): restored = EntityId(key)
case .integer(let key): restored = try EntityId(key)
}
assert(batchID == restored)

let number = try EntityId(7)
assert(number != EntityId("7"))
```

A generated identifier contains a string. Supplied strings preserve their
exact Unicode spelling. Use ``EntityId/value-swift.property`` when mapping
a record that can contain either strings or integers. The display
representation alone loses the distinction.

## Choosing equality

Subclass ``Entity`` for a concept that retains its identity through state
changes. Two instances compare equal only when their concrete types and
identifiers match. Use ``AggregateRoot`` for the entity controlling changes
to a group of related objects. Validate a transition before returning a
new snapshot with the same identifier.

Make a value such as a capacity an immutable struct. Conforming to
``ValueObject`` allows synthesized equality for equatable fields.

```swift
struct Capacity: ValueObject, Sendable {
  let count: Int
}

final class Batch: AggregateRoot {
  let capacity: Capacity

  init(capacity: Capacity, id: EntityId = EntityId()) {
    self.capacity = capacity
    super.init(id: id)
  }
}

let original = Batch(capacity: Capacity(count: 4), id: batchID)
let updated = Batch(capacity: Capacity(count: 8), id: original.id)
assert(original == updated)
assert(original.capacity != updated.capacity)
```

Open entity classes allow mutable subclasses and have no `Sendable`
conformance. Keep reference models within their isolation boundary.

## Reporting an outcome

Use the standard ``Swift/Result`` type. BoundedKit adds `ok` and `fail`
factories while preserving exhaustive switching and typed errors.

```swift
enum BatchError: Error { case full }

let count: Result<Int, BatchError> = .ok(2)
let saved: Result<Void, BatchError> = .ok()
let rejected: Result<Void, BatchError> = .fail(.full)
```

Use `.ok()` only for `Void` success. Pass errors to `.fail(_:)`. Passing an
error to `.ok(_:)` violates its precondition.

## Coordinating an operation

Implement ``UseCase`` with an asynchronous `execute(_:)` method. Choose
`Void` for an operation without input or output. A ``Validator`` returns
a synchronous result with `Void` success. Combine rules using
``ValidationDecorator`` to stop at the first rejection. The decorator
runs rules in registration order. A rule added during validation takes
effect on the next call. Use ``UseCaseError`` for a simple message or
define a more specific failure.

```swift
struct Nonnegative: Validator {
  func validate(_ input: Int) -> Result<Void, UseCaseError> {
    input >= 0 ? .ok() : .fail(UseCaseError("Negative capacity"))
  }
}

let checks = ValidationDecorator<Int, UseCaseError>().add(validator: Nonnegative())
if case .failure(let error) = checks.validate(-1) {
  print(error.message) // Negative capacity
}
```

A ``Mapper`` restores a valid domain model from a record through
`toDomain(_:)` and projects a model through `toRepresentation(_:)`.
Leave I/O to an adapter in the consuming project.

## Topics

### Identity and values

- ``EntityId``
- ``Entity``
- ``AggregateRoot``
- ``ValueObject``

### Outcomes

- ``Swift/Result``

### Application

- ``UseCase``
- ``UseCaseError``
- ``Validator``
- ``ValidationDecorator``

### Infrastructure

- ``Mapper``
