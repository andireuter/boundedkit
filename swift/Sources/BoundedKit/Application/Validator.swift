/// A synchronous rule that observes a typed input without transforming it.
public protocol Validator<Input, Failure> {
  /// The value to check.
  associatedtype Input

  /// The rejection returned by this rule.
  associatedtype Failure: Error = UseCaseError

  /// Returns void success or a typed rejection.
  func validate(_ input: Input) -> Result<Void, Failure>
}
