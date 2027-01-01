# EntityId v1

An identifier is an immutable string or integer. Creating one without input
generates a fresh, lowercase UUID version 4 string with standard hyphens.
Restoring that string gives an equal identifier. An empty string and zero
are explicit inputs.

Preserve supplied Unicode scalar sequences exactly, including case, spacing,
leading zeros and normalization form. Integers range from −9,007,199,254,740,991
through 9,007,199,254,740,991 inclusive. Reject integers outside the range
without rounding or generating a replacement. Fractional values, nonfinite
numbers, nulls, booleans and objects are outside the input domain.

Two identifiers are equal exactly when both kind and value match. Equality
is reflexive, symmetric and transitive. Render strings unchanged and integers
in base ten without padding, grouping or a leading plus sign. Zero renders
as "0". The display text alone does not encode the kind.

## Fixture operations

- `generate` checks that an omitted input yields a nonempty string that
  restores the same identity.
- `compare` restores `left` and `right`, checks each stored kind and value,
  compares in both directions against `equal` and checks the left display
  against `text`.
- `reject` tries to restore `input` and expects a range failure.

## Required cases

| Case | Behavior |
| --- | --- |
| `domain.v1.entity-id.generated` | Restore a generated ID |
| `domain.v1.entity-id.empty` | Preserve an empty string |
| `domain.v1.entity-id.zero` | Preserve integer zero |
| `domain.v1.entity-id.kind` | Distinguish matching text from a number |
| `domain.v1.entity-id.same-string` | Restore a batch ID |
| `domain.v1.entity-id.different-string` | Preserve case |
| `domain.v1.entity-id.verbatim` | Preserve whitespace and leading zeros |
| `domain.v1.entity-id.unicode` | Distinguish canonical spellings |
| `domain.v1.entity-id.negative` | Compare signed integers |
| `domain.v1.entity-id.maximum` | Accept the upper limit |
| `domain.v1.entity-id.minimum` | Accept the lower limit |
| `domain.v1.entity-id.overflow` | Reject the integer above the upper limit |
| `domain.v1.entity-id.underflow` | Reject the integer below the lower limit |
