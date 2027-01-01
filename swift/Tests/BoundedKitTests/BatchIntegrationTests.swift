import BoundedKit
import Testing

private final class Store {
  private(set) var record: BatchRecord
  private(set) var reads = 0
  private(set) var writes = 0

  init(_ record: BatchRecord) {
    self.record = record
  }

  func read() async -> BatchRecord {
    reads += 1
    return record
  }

  func write(_ value: BatchRecord) async {
    writes += 1
    record = value
  }
}

private struct SizeRule: Validator {
  func validate(_ input: Int) -> Result<Void, UseCaseError> {
    input < 0 ? .fail(UseCaseError("negative size")) : .ok()
  }
}

private struct Append: UseCase {
  let store: Store
  let mapper = BatchMapper()
  let rules = ValidationDecorator<Int, UseCaseError>().add(validator: SizeRule())

  func execute(_ input: Int) async -> Result<Batch, UseCaseError> {
    if case .failure(let error) = rules.validate(input) { return .fail(error) }
    switch mapper.toDomain(await store.read()) {
    case .failure(let error): return .fail(error)
    case .success(let batch):
      do {
        let updated = try batch.appending(Item(size: input))
        await store.write(mapper.toRepresentation(updated))
        return .ok(updated)
      } catch {
        return .fail(UseCaseError(error.rawValue))
      }
    }
  }
}

private struct BatchScenario: SharedScenario {
  let id: String
  let operation: String
  let limit: Int
  let closed: Bool
  let sizes: [Int]
  let add: Int
  let reads: Int
  let writes: Int
  let after: [Int]
  let failure: String?

  func verify() async throws {
    try #require(operation == "append")
    let original = BatchRecord(
      key: .string(""), limit: limit, closed: closed,
      items: sizes.enumerated().map {
        .init(key: .integer(Int64($0.offset)), size: $0.element)
      })
    let store = Store(original)
    let result = await Append(store: store).execute(add)
    try #require(store.reads == reads)
    try #require(store.writes == writes)
    try #require(store.record.items.map(\.size) == after)
    try #require(original.items.map(\.size) == sizes)
    switch result {
    case .failure(let error):
      try #require(error.message == failure)
      try #require(store.record == original)
    case .success(let batch):
      try #require(failure == nil)
      try #require(batch.id.value == original.key)
      try #require(store.record == BatchMapper().toRepresentation(batch))
      try #require(Array(store.record.items.dropLast()) == original.items)
    }
  }
}

@Test("Validate, load, map, transition and save")
func batchIntegration() async throws {
  try await verifyCases("batch-integration", BatchScenario.self, layer: .application)
}
