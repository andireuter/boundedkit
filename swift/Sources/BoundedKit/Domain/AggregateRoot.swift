/// The entity through which a domain controls changes to an aggregate.
///
/// Define invariant checks and transitions on the concrete root. Keep its
/// state private or immutable and carry its identifier into each new snapshot.
/// A root-only operation can accept an AggregateRoot without accepting child entities.
open class AggregateRoot: Entity {}
