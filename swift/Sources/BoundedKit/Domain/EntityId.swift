import Foundation

/// An immutable identifier with exact string or safe integer identity.
public struct EntityId: Hashable, Sendable, CustomStringConvertible {
  /// The original identifier, with its kind preserved.
  public enum Value: Hashable, Sendable {
    /// A Unicode string, including the empty string.
    case string(String)
    /// A whole number in the shared safe integer range.
    case integer(Int64)

    /// Compares the exact spelling of strings across platforms.
    public static func == (lhs: Self, rhs: Self) -> Bool {
      switch (lhs, rhs) {
      case (.string(let a), .string(let b)):
        a.utf8.elementsEqual(b.utf8)
      case (.integer(let a), .integer(let b)):
        a == b
      default:
        false
      }
    }
  }

  /// A failure to represent a supplied identifier without loss.
  public enum ValidationError: Error {
    /// The integer exceeds the interoperable range in either direction.
    case integerOutOfRange
  }

  /// The stored identifier, including its original kind.
  public let value: Value

  /// Generates a lowercase UUID version 4 string.
  public init() {
    self.init(UUID().uuidString.lowercased())
  }

  /// Restores a string without normalization.
  public init(_ value: String) {
    self.value = .string(value)
  }

  /// Restores an integer between −9,007,199,254,740,991 and 9,007,199,254,740,991.
  ///
  /// - Throws: ``ValidationError/integerOutOfRange`` for a larger magnitude.
  public init(_ value: some BinaryInteger) throws {
    let limit: Int64 = 9_007_199_254_740_991
    guard let integer = Int64(exactly: value), (-limit...limit).contains(integer) else {
      throw ValidationError.integerOutOfRange
    }
    self.value = .integer(integer)
  }

  /// Display text for interpolation. Use ``value`` to retain the kind.
  public var description: String {
    switch value {
    case .string(let string): string
    case .integer(let integer): String(integer)
    }
  }
}
