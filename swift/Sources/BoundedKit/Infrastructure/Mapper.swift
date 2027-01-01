/// Synchronous translation between a domain type and one external representation.
public protocol Mapper<Model, Representation, Failure> {
  /// The validated domain type.
  associatedtype Model

  /// The external data type accepted and produced by this adapter.
  associatedtype Representation

  /// The reason an external value could not be restored.
  associatedtype Failure: Error

  /// Restores a validated model or reports why the representation is invalid.
  func toDomain(_ record: Representation) -> Result<Model, Failure>

  /// Projects a valid model without performing I/O.
  func toRepresentation(_ model: Model) -> Representation
}
