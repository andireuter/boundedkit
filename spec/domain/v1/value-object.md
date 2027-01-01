# ValueObject v1

A value object describes a domain concept by its complete value. Give it
immutable named properties. A change produces another value. Instance
identity, construction order and the order in which fields are supplied
have no effect on equality.

Two value objects are equal if and only if they have the same concrete
domain type and all corresponding value components are equal. Different
types remain distinct even with identical fields. Compare nested values
by their own semantics and ordered collections by length and element
position. Use each component's domain equality without converting objects
to serialized text. A missing value or an unrelated object is unequal.

Equality is reflexive, symmetric and transitive. A concrete model defines
its value components. Exclude derived properties and incidental caches.

## Fixture operations

`compare` creates independent values from `left` and `right`. Check
reflexivity and the expected `equal` in both directions. The inputs are a capacity or offset
with a count, a named label, or settings with a nested capacity and label.

## Required cases

| Case | Behavior |
| --- | --- |
| `domain.v1.value-object.same` | Compare equal capacities |
| `domain.v1.value-object.different` | Compare unequal capacities |
| `domain.v1.value-object.different-type` | Distinguish capacity from offset |
| `domain.v1.value-object.label` | Compare labels by text |
| `domain.v1.value-object.nested` | Compare separate values with reordered fields |
| `domain.v1.value-object.capacity` | Detect a change to the first component |
| `domain.v1.value-object.name` | Detect a change to the second component |
