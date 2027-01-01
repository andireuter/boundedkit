import BoundedKit

protocol BatchRepository {
  func findById(_ id: EntityId) async -> Batch?

  func save(_ batch: Batch) async
}

final class InMemoryBatchRepository: BatchRepository {
  private var snapshots: [EntityId: Batch] = [:]

  func findById(_ id: EntityId) async -> Batch? {
    snapshots[id]
  }

  func save(_ batch: Batch) async {
    snapshots[batch.id] = batch
  }
}
