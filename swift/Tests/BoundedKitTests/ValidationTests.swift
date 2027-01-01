import BoundedKit
import Testing

private struct Minimum: Validator {
  let limit: Int

  func validate(_ input: Int) -> Result<Void, UseCaseError> {
    input < limit ? .fail(UseCaseError("below minimum")) : .ok()
  }
}

private struct Check: SharedScenario {
  let id: String
  let operation: String
  let input: Int
  let minimum: Int
  let accepted: Bool
  let failure: String?

  func verify() throws {
    try #require(operation == "check")
    switch Minimum(limit: minimum).validate(input) {
    case .success: try #require(accepted)
    case .failure(let error):
      try #require(!accepted)
      try #require(error.message == failure)
    }
  }
}

private final class Rejection: Error {}

private struct Rule: Validator {
  let check: (Int) -> Result<Void, Rejection>

  func validate(_ input: Int) -> Result<Void, Rejection> {
    check(input)
  }
}

private struct Pipeline: SharedScenario {
  let id: String
  let operation: String
  let input: Int
  let order: [String]
  let reject: [String]
  let calls: [String]
  let failure: String?

  func verify() throws {
    try #require(operation == "validate")
    let decorator = ValidationDecorator<Int, Rejection>()
    var recorded: [String] = []
    var inputs: [Int] = []
    let failures = Dictionary(uniqueKeysWithValues: reject.map { ($0, Rejection()) })
    for name in order {
      let rule = Rule { value in
        recorded.append(name)
        inputs.append(value)
        if let rejection = failures[name] { return .fail(rejection) }
        return .ok()
      }
      let returned = decorator.add(validator: rule)
      try #require(returned === decorator)
    }

    for _ in 0..<2 {
      recorded.removeAll()
      inputs.removeAll()
      let result = decorator.validate(input)
      try #require(recorded == calls)
      try #require(inputs == Array(repeating: input, count: calls.count))
      switch result {
      case .success: try #require(failure == nil)
      case .failure(let error):
        let name = try #require(failure)
        try #require(error === failures[name])
      }
    }
  }
}

@Test("Validator and ValidationDecorator v1")
func validation() async throws {
  try await verifyCases("validator", Check.self, layer: .application)
  try await verifyCases("validation-decorator", Pipeline.self, layer: .application)
}

@Test("A registration during validation first runs on the next call")
func deferredRegistration() throws {
  let decorator = ValidationDecorator<Int, Rejection>()
  let error = Rejection()
  decorator.add(
    validator: Rule { [weak decorator] _ in
      decorator?.add(validator: Rule { _ in .fail(error) })
      return .ok()
    })
  try decorator.validate(1).get()
  #expect(throws: Rejection.self) { try decorator.validate(1).get() }
}
