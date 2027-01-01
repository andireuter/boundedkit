import BoundedKit
import Testing

private struct DoubleValue: UseCase {
  func execute(_ input: Int) async -> Result<Int, UseCaseError> {
    await Task.yield()
    return input < 0 ? .fail(UseCaseError("negative")) : .ok(input * 2)
  }
}

private final class Command: UseCase {
  private(set) var calls = 0

  func execute(_ input: Void) async -> Result<Void, UseCaseError> {
    await Task.yield()
    calls += 1
    return .ok()
  }
}

private struct Request: SharedScenario {
  enum Operation: String, Decodable { case execute, complete }
  let id: String
  let operation: Operation
  let input: Int?
  let output: Int?
  let failure: String?

  func verify() async throws {
    switch operation {
    case .execute:
      let useCase: any UseCase<Int, Int, UseCaseError> = DoubleValue()
      let result = await useCase.execute(try #require(input))
      switch result {
      case .success(let value): try #require(output == value)
      case .failure(let error): try #require(failure == error.message)
      }
    case .complete:
      let command = Command()
      try await command.execute().get()
      try #require(command.calls == 1)
    }
  }
}

private struct FailureCase: SharedScenario {
  let id: String
  let operation: String
  let message: String

  func verify() throws {
    try #require(operation == "describe")
    let error = UseCaseError(message)
    try #require(error.message.utf8.elementsEqual(message.utf8))
    try #require(error.errorDescription == message)
    let result: Result<Int, UseCaseError> = .fail(error)
    try #require(result == .failure(error))
  }
}

@Test("UseCase and UseCaseError v1")
func useCases() async throws {
  try await verifyCases("use-case", Request.self, layer: .application)
  try await verifyCases("use-case-error", FailureCase.self, layer: .application)
}
