# Mapper v1

A mapper translates between a specific domain model and an external
representation. `toDomain` validates an external value and returns either a
valid model or a typed failure. `toRepresentation` projects a valid model
into a representation without I/O. Both operations are synchronous.
Preserve domain identity, identifier kind and all meaningful data on a
round trip. Keep external field names and storage details out of the model.

`round-trip` maps a record containing a `key` and a nonnegative `limit`
into a batch and checks its ID and capacity. Map it back and compare the
record. `reject` checks the failure message for a negative limit.

## Required cases

| Case | Behavior |
| --- | --- |
| `infrastructure.v1.mapper.string` | Preserve a string key and capacity |
| `infrastructure.v1.mapper.zero` | Preserve numeric zero and a zero limit |
| `infrastructure.v1.mapper.empty` | Preserve an empty string key |
| `infrastructure.v1.mapper.invalid` | Reject invalid input before constructing a model |
