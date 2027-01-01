# AggregateRoot v1

An aggregate root is the [entity](entity.md) through which callers change
an aggregate. A contract requiring a root must distinguish it from an
ordinary entity. Roots follow the same concrete type and ID equality rules
as other entities, including when compared through an entity reference.

The root owns its invariants and controls access to the state it encloses.
A successful transition returns a new snapshot of the same type with the
same ID. Existing snapshots remain unchanged. Reject an invalid transition
without partial changes. Callers must not be able to mutate the aggregate
by retaining input collections or changing a returned collection.

The toolkit supplies the identity and root distinction. A concrete domain
defines the allowed transitions, state representation and failure reporting.

## Fixture operations

- `compare` compares a batch with another batch or one item. Restore
  the specified keys and check `equal` in both directions.
- `append` constructs a batch with a `key`, item limit `count`, `closed`
  flag and list of item `sizes`. Append an item of size `add`. Reject
  closed batches before checking capacity. Compare `outcome` and
  `sizesAfter`, and verify that the original snapshot is unchanged.

## Required cases

| Case | Behavior |
| --- | --- |
| `domain.v1.aggregate-root.restored` | Restore a root with the same identity |
| `domain.v1.aggregate-root.different-id` | Distinguish separate roots |
| `domain.v1.aggregate-root.child` | Keep a root and a child with the same ID distinct |
| `domain.v1.aggregate-root.first-item` | Append to an empty batch |
| `domain.v1.aggregate-root.append` | Preserve order, identity and the prior snapshot |
| `domain.v1.aggregate-root.closed` | Reject additions after closure |
| `domain.v1.aggregate-root.full` | Reject additions at capacity |
| `domain.v1.aggregate-root.precedence` | Check closure before capacity |
