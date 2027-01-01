/// A domain object identified by its concrete type and stable identifier.
///
/// Declare domain properties on a concrete subclass. When restoring another
/// snapshot of the same entity, pass the original identifier to the initializer.
open class Entity: Identifiable, Equatable {
  /// The immutable identifier shared by all snapshots of this entity.
  public let id: EntityId

  /// Creates an entity with a supplied identifier or generates a fresh one.
  public init(id: EntityId = EntityId()) {
    self.id = id
  }

  /// Compares an optional entity by concrete type and identifier.
  public final func equals(_ other: Entity?) -> Bool {
    guard let other else { return false }
    return self == other
  }

  /// Compares identity independently of other domain state.
  public static func == (lhs: Entity, rhs: Entity) -> Bool {
    type(of: lhs) == type(of: rhs) && lhs.id == rhs.id
  }
}
