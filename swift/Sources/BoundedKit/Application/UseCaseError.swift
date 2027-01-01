import Foundation

/// A concurrency-safe message describing an application failure.
public struct UseCaseError: LocalizedError, Equatable, Sendable {
  /// The developer-readable message supplied by the caller.
  public let message: String

  /// Preserves the supplied text, including an empty message.
  public init(_ message: String) {
    self.message = message
  }

  /// The same message for Foundation error presentation.
  public var errorDescription: String? { message }
}
