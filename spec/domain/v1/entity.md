# Entity v1

An entity represents one domain concept over time. Give it named domain
properties and one immutable [EntityId](entity-id.md). Generate a fresh ID
when none is supplied. Preserve a supplied ID including its kind and exact
value. Domain behavior can change state without changing identity.

Two entities are equal if and only if their concrete domain types and IDs
match. Compare actual types even when both objects are viewed as entities.
A specialized type and its parent are distinct. Ignore all other properties,
including mutable state. Equality is reflexive, symmetric and transitive.
An absent entity or an unrelated value cannot be equal to an entity.

## Fixture operations

- `generate` creates an item without a supplied ID. A new snapshot
  using that ID must represent the same entity.
- `compare` constructs independent snapshots from `left` and `right`.
  Each contains a `kind`, an identifier `key` and `size`. The types `item` and
  `revision` have identical fields. Check restoration
  of both IDs, reflexivity and the expected `equal` in both directions.

## Required cases

| Case | Behavior |
| --- | --- |
| `domain.v1.entity.generated` | Keep a generated identity across snapshots |
| `domain.v1.entity.restored` | Restore an item as a separate instance |
| `domain.v1.entity.changed-state` | Ignore a change in size |
| `domain.v1.entity.different-id` | Distinguish items with identical state |
| `domain.v1.entity.different-type` | Distinguish unrelated types with identical IDs and state |
| `domain.v1.entity.id-kind` | Retain identifier kind during comparison |
| `domain.v1.entity.zero` | Keep numeric zero |
| `domain.v1.entity.empty` | Keep the empty string |
