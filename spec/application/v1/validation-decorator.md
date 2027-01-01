# ValidationDecorator v1

Compose [validators](validator.md) for a single input and failure type.
Both types are fixed for the lifetime of the mutable decorator. A second
reference must not permit registering a rule that requires narrower input
or returns a broader failure. Callers that only run checks can use the
validator contract.

Adding a validator appends a registration and returns the same decorator.
Each validation uses the registrations present when the call began. Run
them synchronously in insertion order, including duplicates. Pass each
validator the original input. Stop at the first rejection and return that
failure unchanged. An empty list or all successful checks yield void success.
Each new call starts at the beginning. Configure and run a decorator within
one isolation boundary.

`validate` registers named checks in `order`. Names in `reject` fail with
their own error. Check the observed `calls`, including input propagation,
and the expected `failure` or success. Run twice to verify reuse.

## Required cases

| Case | Behavior |
| --- | --- |
| `application.v1.validation-decorator.empty` | Succeed without validators |
| `application.v1.validation-decorator.ordered` | Respect registration order |
| `application.v1.validation-decorator.duplicate` | Keep duplicate registrations |
| `application.v1.validation-decorator.first` | Avoid later calls after initial rejection |
| `application.v1.validation-decorator.middle` | Preserve the first failure after success |
| `application.v1.validation-decorator.last` | Propagate the last check's failure |
