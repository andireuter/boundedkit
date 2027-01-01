/// An asynchronous application operation with typed input, output and failure.
public protocol UseCase<Input, Output, Failure> {
  /// The required request, or Void for input-free operations.
  associatedtype Input

  /// The successful payload, or Void for a command without output.
  associatedtype Output

  /// The expected application failure.
  associatedtype Failure: Error = UseCaseError

  /// Executes one request and returns its outcome.
  func execute(_ input: Input) async -> Result<Output, Failure>
}

extension UseCase where Input == Void {
  /// Execute an input-free operation.
  public func execute() async -> Result<Output, Failure> {
    await execute(())
  }
}
