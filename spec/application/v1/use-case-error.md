# UseCaseError v1

The supplied application error carries a developer-readable message
and participates in normal platform error handling. Preserve the message
exactly, including whitespace and empty strings. No logging, localization
lookup or error codes are required. Consumers may define other error types.

`describe` builds an error with `message`, checks its public and platform
message, and sends it through a failed result without rewriting it.

## Required cases

| Case | Behavior |
| --- | --- |
| `application.v1.use-case-error.message` | Preserve Unicode and whitespace |
| `application.v1.use-case-error.empty` | Keep an empty message |
