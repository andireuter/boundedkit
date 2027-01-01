import BoundedKit
import Testing

private struct Input: Decodable {
  enum Kind: String, Decodable {
    case capacity
    case offset
    case label, settings
  }

  let kind: Kind
  let count: Int?
  let label: String?

  func value() throws -> any ValueObject {
    switch kind {
    case .capacity:
      Capacity(count: try #require(count))
    case .offset:
      Offset(count: try #require(count))
    case .label:
      Label(label: try #require(label))
    case .settings:
      Settings(
        capacity: Capacity(count: try #require(count)),
        label: Label(label: try #require(label))
      )
    }
  }
}

private struct Scenario: SharedScenario {
  let id: String
  let operation: String
  let left: Input
  let right: Input
  let equal: Bool

  func verify() throws {
    try #require(operation == "compare")
    let a = try left.value()
    let b = try right.value()
    try #require(a.equals(a))
    try #require(a.equals(b) == equal)
    try #require(b.equals(a) == equal)
  }
}

@Test("ValueObject v1 shared cases")
func valueObjectContract() async throws {
  try await verifyCases("value-object", Scenario.self)
}
