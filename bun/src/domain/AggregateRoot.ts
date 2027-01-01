import { Entity } from "./Entity.js"

/**
 * The entity through which a domain controls changes to an aggregate.
 * Implement transitions on the concrete root and carry its ID into each
 * new snapshot. Protect child collections from external mutation.
 */
export abstract class AggregateRoot extends Entity {
  // Keep plain entities out of root-only contracts without emitting a field.
  declare private readonly aggregateRoot: void
}
