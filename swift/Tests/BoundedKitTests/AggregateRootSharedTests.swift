import BoundedKit
import Testing

private struct Scenario: SharedScenario {
  enum Operation: String, Decodable {
    case compare, append
  }

  enum Kind: String, Decodable {
    case batch, item
  }

  let id: String
  let operation: Operation
  let left: String?
  let right: String?
  let kind: Kind?
  let equal: Bool?
  let key: IdentifierInput?
  let count: Int?
  let closed: Bool?
  let sizes: [Int]?
  let add: Int?
  let outcome: String?
  let sizesAfter: [Int]?

  func verify() throws {
    switch operation {
    case .compare:
      let root: Entity = Batch(id: EntityId(try #require(left)))
      let otherID = EntityId(try #require(right))
      let otherKind = try #require(kind)
      let expected = try #require(equal as Bool?)
      let other: Entity
      switch otherKind {
      case .batch: other = Batch(id: otherID)
      case .item: other = Item(size: 2, id: otherID)
      }
      try #require(root is AggregateRoot)
      try #require((other is AggregateRoot) == (otherKind == .batch))
      try #require((root == other) == expected)
      try #require(other.equals(root) == expected)
    case .append:
      try verifyTransition()
    }
  }

  private func verifyTransition() throws {
    let identity = try #require(key).restore()
    let capacity = Capacity(count: try #require(count))
    let isClosed = try #require(closed as Bool?)
    let before = try #require(sizes)
    let item = Item(size: try #require(add))
    let expected = try #require(outcome)
    let after = try #require(sizesAfter)
    let original = Batch(
      id: identity, capacity: capacity, closed: isClosed, items: before.map { Item(size: $0) }
    )

    let current: Batch
    if expected == "accepted" {
      current = try original.appending(item)
      try #require(current !== original)
      try #require(current == original)
      try #require(current.id == identity)
    } else {
      let rejection = try #require(Batch.Rejection(rawValue: expected))
      try #require(throws: rejection) { try original.appending(item) }
      current = original
    }
    try #require(original.id == identity)
    try #require(original.capacity == capacity)
    try #require(original.closed == isClosed)
    try #require(original.items.map(\.size) == before)
    try #require(current.items.map(\.size) == after)
  }
}

@Test("AggregateRoot v1 shared cases")
func aggregateRootContract() async throws {
  try await verifyCases("aggregate-root", Scenario.self)
}
