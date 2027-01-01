import BoundedKit
import Testing

private struct Snapshot: Decodable {
  enum Kind: String, Decodable {
    case item, revision
  }

  let kind: Kind
  let key: IdentifierInput
  let size: Int

  func restore() throws -> Entity {
    let id = try key.restore()
    let entity: Entity
    switch kind {
    case .item: entity = Item(size: size, id: id)
    case .revision: entity = Revision(size: size, id: id)
    }
    try #require(entity.id == id)
    return entity
  }
}

private struct Scenario: SharedScenario {
  enum Operation: String, Decodable {
    case generate, compare
  }

  let id: String
  let operation: Operation
  let left: Snapshot?
  let right: Snapshot?
  let equal: Bool?

  func verify() throws {
    switch operation {
    case .generate:
      let item = Item(size: 2)
      let snapshot = Item(size: 3, id: item.id)
      try #require(item == snapshot)
    case .compare:
      let a = try #require(left).restore()
      let b = try #require(right).restore()
      let expected = try #require(equal as Bool?)
      try #require(a !== b)
      try #require(a == a)
      try #require((a == b) == expected)
      try #require(b.equals(a) == expected)
    }
  }
}

@Test("Entity v1 shared cases")
func entityContract() async throws {
  try await verifyCases("entity", Scenario.self)
}
