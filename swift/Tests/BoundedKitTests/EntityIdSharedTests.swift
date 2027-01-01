import BoundedKit
import Testing

private struct Scenario: SharedScenario {
  enum Operation: String, Decodable {
    case generate, compare, reject
  }

  let id: String
  let operation: Operation
  let left: IdentifierInput?
  let right: IdentifierInput?
  let equal: Bool?
  let text: String?
  let input: Int64?

  func verify() throws {
    switch operation {
    case .generate:
      let generated = EntityId()
      try #require(!generated.description.isEmpty)
      try #require(generated == EntityId(generated.description))
    case .compare:
      let a = try #require(left).restore()
      let b = try #require(right).restore()
      let expected = try #require(equal as Bool?)
      let display = try #require(text)
      try #require(a == a)
      try #require((a == b) == expected)
      try #require((b == a) == expected)
      try #require(a.description.utf8.elementsEqual(display.utf8))
    case .reject:
      let invalid = try #require(input)
      try #require(throws: EntityId.ValidationError.integerOutOfRange) {
        try EntityId(invalid)
      }
    }
  }
}

@Test("EntityId v1 shared cases")
func entityIdContract() async throws {
  try await verifyCases("entity-id", Scenario.self)
}
