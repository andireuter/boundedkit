import { EntityId } from "./EntityId.js"

/** A domain object identified by its concrete type and immutable ID. */
export abstract class Entity {
  /** Stable across changes to the entity's domain state. */
  declare readonly id: EntityId

  /** Supply an existing ID when restoring an entity. Omit it for a new identity. */
  constructor(id: EntityId = new EntityId()) {
    if (!(id instanceof EntityId)) {
      throw new TypeError("Entity requires an EntityId")
    }
    // A non-writable, non-configurable own property also protects JavaScript callers.
    Object.defineProperty(this, "id", { value: id, enumerable: true })
  }

  /** Compare exact runtime types and IDs, ignoring all other state. */
  equals(other: unknown): boolean {
    return (
      other instanceof Entity &&
      Object.getPrototypeOf(this) === Object.getPrototypeOf(other) &&
      this.id.equals(other.id)
    )
  }
}
