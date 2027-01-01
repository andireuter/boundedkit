# Repository v1

A repository is a domain-specific boundary for retrieving or recording
[aggregate roots](aggregate-root.md). Define only the operations a bounded
context needs. The consumer supplies their implementation. Keep persistence
types, storage keys and framework concerns out of the domain.

The shared design prescribes no generic CRUD operations and needs no empty
base interface. Verify it through a test-only BatchRepository with
asynchronous save and lookup operations. This example replaces a snapshot
when the same identity is saved again and returns absence for a missing ID.
The lookup respects both identifier kind and value. Other contexts can
choose different operations, consistency guarantees and failure handling.

## Fixture operations

`lookup` starts with an empty in-memory repository. Save each entry from
`writes` as a batch identified by `key` with a capacity of `count`.
Look up a separately restored `query` ID. Compare the returned root's ID
and capacity with the request and `expectedCount`. A null expectation means
no match.

## Required cases

| Case | Behavior |
| --- | --- |
| `domain.v1.repository.missing` | Report an unknown batch |
| `domain.v1.repository.restore` | Find a batch by a restored identifier |
| `domain.v1.repository.replace` | Return the latest snapshot for an identity |
| `domain.v1.repository.kind` | Separate numeric and textual keys |
