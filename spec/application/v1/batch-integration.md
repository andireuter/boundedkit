# Application integration v1

This test-only operation combines an asynchronous use case, validation,
mapping, an aggregate and a recording store. It adds no library API.

For `append`, start with a stored batch having the specified `limit`,
`closed` flag and item `sizes`. Validate that `add` is nonnegative before
reading. Load one record, restore it using the mapper, and request a new
snapshot. On success save the projection once. Propagate the first
failure and leave storage unchanged on rejection.

Check `reads`, `writes`, the ordered `after` sizes and any `failure`.
A saved snapshot must retain its root and existing child identifiers,
include the new item, and leave the input record intact.

## Required cases

| Case | Behavior |
| --- | --- |
| `application.v1.batch-integration.create` | Accept zero size |
| `application.v1.batch-integration.append` | Keep the original order and identities |
| `application.v1.batch-integration.validation` | Reject invalid input before lookup |
| `application.v1.batch-integration.mapping` | Stop when restoration fails |
| `application.v1.batch-integration.closed` | Respect aggregate closure |
| `application.v1.batch-integration.full` | Respect capacity without saving |
