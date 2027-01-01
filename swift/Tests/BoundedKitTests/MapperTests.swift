import BoundedKit
import Testing

private struct Mapping: SharedScenario {
  let id: String
  let operation: String
  let key: IdentifierInput
  let limit: Int
  let failure: String?

  func verify() throws {
    let mapper: any Mapper<Batch, BatchRecord, UseCaseError> = BatchMapper()
    let identity = try key.restore()
    let record = BatchRecord(key: identity.value, limit: limit, closed: false, items: [])
    switch mapper.toDomain(record) {
    case .success(let batch):
      try #require(operation == "round-trip")
      try #require(batch.id == identity)
      try #require(batch.capacity.count == limit)
      try #require(mapper.toRepresentation(batch) == record)
    case .failure(let error):
      try #require(operation == "reject")
      try #require(error.message == failure)
    }
  }
}

@Test("Mapper v1")
func mapperContract() async throws {
  try await verifyCases("mapper", Mapping.self, layer: .infrastructure)
}

@Test("Mapping preserves child IDs and closed state")
func mapItems() throws {
  let record = BatchRecord(
    key: .string(""), limit: 2, closed: true, items: [.init(key: .integer(0), size: 8)])
  let mapper = BatchMapper()
  let restored = try mapper.toDomain(record).get()
  #expect(mapper.toRepresentation(restored) == record)
}
