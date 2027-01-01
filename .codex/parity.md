# Feature parity

| Feature | Specification | Bun implementation | Swift implementation | Shared tests | Verification status |
| --- | --- | --- | --- | --- | --- |
| EntityId | [v1](../spec/domain/v1/entity-id.md) | [TypeScript](../bun/src/domain/EntityId.ts) | [Swift](../swift/Sources/BoundedKit/Domain/EntityId.swift) | [13 cases](../spec/domain/v1/tests/entity-id.yaml) | Verified locally in both suites |
| Entity | [v1](../spec/domain/v1/entity.md) | [TypeScript](../bun/src/domain/Entity.ts) | [Swift](../swift/Sources/BoundedKit/Domain/Entity.swift) | [8 cases](../spec/domain/v1/tests/entity.yaml) | Verified locally |
| AggregateRoot | [v1](../spec/domain/v1/aggregate-root.md) | [TypeScript](../bun/src/domain/AggregateRoot.ts) | [Swift](../swift/Sources/BoundedKit/Domain/AggregateRoot.swift) | [8 cases](../spec/domain/v1/tests/aggregate-root.yaml) | Verified locally |
| ValueObject | [v1](../spec/domain/v1/value-object.md) | [TypeScript](../bun/src/domain/ValueObject.ts) | [Swift](../swift/Sources/BoundedKit/Domain/ValueObject.swift) | [7 cases](../spec/domain/v1/tests/value-object.yaml) | Verified locally |
| Result | [v1](../spec/domain/v1/result.md) | [TypeScript](../bun/src/domain/Result.ts) | [Swift](../swift/Sources/BoundedKit/Domain/Result.swift) | [7 cases](../spec/domain/v1/tests/result.yaml) | Verified locally |
| Repository | [v1](../spec/domain/v1/repository.md) | [TypeScript](../bun/mocks/BatchRepository.ts) | [Swift](../swift/Tests/BoundedKitTests/BatchRepository.swift) | [4 cases](../spec/domain/v1/tests/repository.yaml) | Test model verified locally |
| DomainService | [v1](../spec/domain/v1/domain-service.md) | [TypeScript](../bun/mocks/Throughput.ts) | [Swift](../swift/Tests/BoundedKitTests/Throughput.swift) | [5 cases](../spec/domain/v1/tests/domain-service.yaml) | Test model verified locally |
| UseCase | [v1](../spec/application/v1/use-case.md) | [TypeScript](../bun/src/application/UseCase.ts) | [Swift](../swift/Sources/BoundedKit/Application/UseCase.swift) | [4 cases](../spec/application/v1/tests/use-case.yaml) | Verified locally |
| UseCaseError | [v1](../spec/application/v1/use-case-error.md) | [TypeScript](../bun/src/application/UseCaseError.ts) | [Swift](../swift/Sources/BoundedKit/Application/UseCaseError.swift) | [2 cases](../spec/application/v1/tests/use-case-error.yaml) | Verified locally |
| Validator | [v1](../spec/application/v1/validator.md) | [TypeScript](../bun/src/application/Validator.ts) | [Swift](../swift/Sources/BoundedKit/Application/Validator.swift) | [3 cases](../spec/application/v1/tests/validator.yaml) | Verified locally |
| ValidationDecorator | [v1](../spec/application/v1/validation-decorator.md) | [TypeScript](../bun/src/application/ValidationDecorator.ts) | [Swift](../swift/Sources/BoundedKit/Application/ValidationDecorator.swift) | [6 cases](../spec/application/v1/tests/validation-decorator.yaml) | Verified locally |
| Mapper | [v1](../spec/infrastructure/v1/mapper.md) | [TypeScript](../bun/src/infrastructure/Mapper.ts) | [Swift](../swift/Sources/BoundedKit/Infrastructure/Mapper.swift) | [4 cases](../spec/infrastructure/v1/tests/mapper.yaml) | Verified locally |
| Batch integration | [v1](../spec/application/v1/batch-integration.md) | [TypeScript](../bun/tests/integration/Batch.test.ts) | [Swift](../swift/Tests/BoundedKitTests/BatchIntegrationTests.swift) | [6 cases](../spec/application/v1/tests/batch-integration.yaml) | Verified locally |

## EntityId v1

The [Bun adapter](../bun/tests/domain/EntityId.shared.test.ts) and
[Swift adapter](../swift/Tests/BoundedKitTests/EntityIdSharedTests.swift)
read one fixture. The checker matched the required inventory with both
execution reports. Controlled failures in a temporary copy confirmed that
omitting a fixture case or skipping a passing-suite test fails parity.

TypeScript uses a frozen class, primitive value, `equals` and `toString()`.
An omitted argument or `undefined` requests generation. Unsupported dynamic
inputs fail at runtime. Swift uses a checked Sendable, Hashable struct,
a tagged value, `==` and `description`. Unsupported kinds are excluded by
the initializer types. Both reject out-of-range integers. Swift compares
UTF-8 spellings to match exact JavaScript string equality for valid Unicode.

## Entity, AggregateRoot and ValueObject v1

The domain suites cover 23 new shared cases and all 13 ID
cases. Entity identity is the concrete runtime type plus ID. An aggregate
root is a distinct entity subtype. Concrete roots own their invariant
checks and return immutable snapshots. Swift uses typed errors in this
example and TypeScript returns the rejection reason or a new batch.

Swift value structs use synthesized Equatable with a concrete-type guard
for heterogeneous comparisons. TypeScript checks the prototype and then
calls the concrete model's `sameValue` method. Both compose nested equality
without property bags or serialization.

## Result, Repository and DomainService v1

Domain v1 covers 52 shared cases. Swift extends its native
two-parameter Result with `ok` and `fail` factories. TypeScript exports a
frozen discriminated union and factories. Match Swift cases or narrow the
TypeScript union. Void success is explicit in both APIs. Passing an error
to `ok` violates a Swift precondition or throws a TypeScript TypeError.
Both accept a data record with `name` and `message` as a success. Swift
requires conformance to Error for failures. TypeScript checks the declared
Error members and retains an instance check for widened or untyped inputs.

Repository and DomainService refer to test models. Both suites use an
asynchronous batch repository and a throughput calculation. Missing roots
map to Swift `nil` or TypeScript `undefined`. Contexts own their operations.

## Application and infrastructure v1

The application, mapping and integration suites add 25 shared cases,
bringing the total to 77. Use cases return asynchronous typed outcomes,
with unit input or output for a command that needs neither. Swift supplies
a Sendable error struct and TypeScript an Error subclass.

The mutable decorators keep their input and failure types fixed across
references. Swift applies this automatically. TypeScript declares both
parameters invariant. The [package consumer](../scripts/consumers/consumer.mts)
checks the emitted declarations for invalid assignments.

Both validation decorators check a snapshot of the registrations in order,
stop at the first rejection and return void success otherwise. A mapper
restores a typed result and projects a domain value synchronously.
The neutral integration scenario checks read and write counts, refusal
to save rejected changes, and child identity preservation.

In a temporary copy, skipping one Bun integration case or one Swift mapper
case caused parity to fail with the missing ID. After restoring the cases,
both suites reported the full inventory.
