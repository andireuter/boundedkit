/// Applies validators in registration order and preserves the first rejection.
///
/// Configure and call this mutable decorator within one isolation boundary.
/// Registrations made during validation apply to subsequent calls.
public final class ValidationDecorator<Input, Failure: Error>: Validator {
  private var validators: [any Validator<Input, Failure>] = []

  /// Creates an empty sequence that accepts all inputs.
  public init() {}

  /// Appends a registration and returns the same decorator for chaining.
  @discardableResult
  public func add(validator: any Validator<Input, Failure>) -> Self {
    validators.append(validator)
    return self
  }

  /// Runs the registrations present at entry until one fails.
  public func validate(_ input: Input) -> Result<Void, Failure> {
    for validator in validators {
      let result = validator.validate(input)
      if case .failure = result { return result }
    }
    return .ok()
  }
}
