---
name: boundedkit
description: Model a bounded context with BoundedKit or review its language, aggregate boundaries, identity, invariants, validation and storage contracts in Swift, TypeScript or Go.
---

# BoundedKit modeling

For Swift consumers, use SwiftPM. For Go, inspect the consumer's `go.mod`
and any workspace before adding `github.com/andireuter/boundedkit`.
In a Bun project, check `package.json` first. Keep the existing dependency
version. If the dependency is missing, run `bun add @andireuter/boundedkit`
in that project. Bun uses
[npmjs.com](https://www.npmjs.com/package/@andireuter/boundedkit) by default
without authentication.

Start from one operation the business recognizes. Read its request type,
domain code, storage adapter and tests. Identify terms that mean different
things in adjacent contexts. Keep each meaning local and translate at the
boundary. Use the project's own vocabulary.

- Write down what can change while identity stays fixed. Model that object
  as an entity with a stable ID. A numeric key and its text representation
  have different identities. Carry the original kind through storage.
- Group only state that must change consistently. Let one root enforce the
  invariant before constructing its next snapshot. Prevent shared references
  from changing either snapshot.
- For a value object, name every defining component and compare nested
  values using their own equality. Derived totals do not define new state.
- Give a rule spanning multiple objects a named service operation. Put
  repository operations in a context-specific port. Keep mapping, records
  and storage access outside domain types.
- Use the application layer for request validation, lookup, a domain call
  and saving success. Return expected failures through Result. Preserve the
  first rejection and avoid saving partial changes.

## Check the operation

Trace a stored record through restoration, a successful change and saving.
Verify that the original snapshot is unchanged, the new snapshot keeps the
root and existing child IDs, and a record round trip preserves their kinds.
Check that invalid input prevents lookup and a rejected change prevents
saving. Use the consumer's public package imports and native test runner.

For implementation details use the matching `boundedkit-swift`,
`boundedkit-bun` or `boundedkit-go` skill when available. Keep example
vocabulary out of library tests. When working on BoundedKit itself, follow
its versioned specification and parity workflow.
