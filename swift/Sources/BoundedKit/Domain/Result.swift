/// Factory methods for domain outcomes using the standard Swift result type.
extension Swift.Result {
  /// Returns a successful payload. Pass errors to `fail(_:)` instead.
  ///
  /// - Precondition: The value is not an error.
  public static func ok(_ value: Success) -> Self {
    precondition(!(value is any Error), "Use Result.fail for an error")
    return .success(value)
  }

  /// Completes an operation that has no return value.
  public static func ok() -> Self where Success == Void {
    .success(())
  }

  /// Returns a failure preserving the original typed error.
  public static func fail(_ error: Failure) -> Self {
    .failure(error)
  }
}
