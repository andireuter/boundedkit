import BoundedKit
import Testing

private final class InputError: Error {
  let reason: String

  init(reason: String) {
    self.reason = reason
  }
}

private struct Notice: Decodable, Equatable {
  let name: String
  let message: String
}

private enum Payload: Decodable {
  case integer(Int)
  case boolean(Bool)
  case text(String)
  case record(Notice)

  init(from decoder: any Decoder) throws {
    let container = try decoder.singleValueContainer()
    if let number = try? container.decode(Int.self) {
      self = .integer(number)
    } else if let flag = try? container.decode(Bool.self) {
      self = .boolean(flag)
    } else if let text = try? container.decode(String.self) {
      self = .text(text)
    } else {
      self = .record(try container.decode(Notice.self))
    }
  }
}

private struct Scenario: SharedScenario {
  enum Operation: String, Decodable {
    case ok, complete, fail
  }

  let id: String
  let operation: Operation
  let value: Payload?
  let reason: String?

  func verify() throws {
    switch operation {
    case .ok:
      switch try #require(value) {
      case .integer(let number): try verifySuccess(number)
      case .boolean(let flag): try verifySuccess(flag)
      case .text(let text): try verifySuccess(text)
      case .record(let notice): try verifySuccess(notice)
      }
    case .complete:
      let result: Result<Void, InputError> = .ok()
      try result.get()
    case .fail:
      let error = InputError(reason: try #require(reason))
      let result: Result<Int, InputError> = .fail(error)
      guard case .failure(let returned) = result else {
        throw InputError(reason: "Expected failure")
      }
      try #require(returned === error)
    }
  }

  private func verifySuccess<T: Equatable>(_ value: T) throws {
    let result: Result<T, InputError> = .ok(value)
    let returned = try result.get()
    try #require(returned == value)
  }
}

@Test("Result v1 shared cases")
func resultContract() async throws {
  try await verifyCases("result", Scenario.self)
}

@Test("Domain outcomes interoperate with standard Result operations and typed errors")
func standardResult() throws {
  let value: Swift.Result<Int, InputError> = .ok(2)
  let doubled = try value.map { $0 * 2 }.get()
  #expect(doubled == 4)

  let error = InputError(reason: "full")
  let failure: Swift.Result<Void, InputError> = .fail(error)
  #expect(throws: InputError.self) { try failure.get() }
}
