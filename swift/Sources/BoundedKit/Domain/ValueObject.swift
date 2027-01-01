/// A domain concept defined by its concrete type and complete value.
///
/// Prefer immutable structs. Synthesized Equatable compares their stored
/// properties, including nested values and ordered collections.
public protocol ValueObject: Equatable {}

extension ValueObject {
  /// Compares values of potentially different concrete types.
  public func equals(_ other: (any ValueObject)?) -> Bool {
    guard let other, type(of: self) == type(of: other), let value = other as? Self else {
      return false
    }
    return self == value
  }
}
