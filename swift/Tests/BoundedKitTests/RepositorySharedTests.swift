import BoundedKit
import Testing

private struct Scenario: SharedScenario {
  struct Write: Decodable {
    let key: IdentifierInput
    let count: Int
  }

  let id: String
  let operation: String
  let writes: [Write]
  let query: IdentifierInput
  let expectedCount: Int?

  func verify() async throws {
    try #require(operation == "lookup")
    let repository: any BatchRepository = InMemoryBatchRepository()
    for write in writes {
      let root = Batch(id: try write.key.restore(), capacity: Capacity(count: write.count))
      await repository.save(root)
    }

    let identity = try query.restore()
    let found = await repository.findById(identity)
    if let expectedCount {
      let root = try #require(found)
      try #require(root.id == identity)
      try #require(root.capacity.count == expectedCount)
    } else {
      try #require(found == nil)
    }
  }
}

@Test("Repository v1 shared cases")
func repositoryContract() async throws {
  try await verifyCases("repository", Scenario.self)
}
