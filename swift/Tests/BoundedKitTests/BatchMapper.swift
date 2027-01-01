import BoundedKit

struct BatchRecord: Equatable {
  struct Entry: Equatable {
    let key: EntityId.Value
    let size: Int
  }

  let key: EntityId.Value
  let limit: Int
  let closed: Bool
  let items: [Entry]
}

private func restore(_ key: EntityId.Value) throws -> EntityId {
  switch key {
  case .string(let value): EntityId(value)
  case .integer(let value): try EntityId(value)
  }
}

struct BatchMapper: Mapper {
  func toDomain(_ record: BatchRecord) -> Result<Batch, UseCaseError> {
    guard record.limit >= 0 else { return .fail(UseCaseError("negative limit")) }
    do {
      let items = try record.items.map { Item(size: $0.size, id: try restore($0.key)) }
      return .ok(
        Batch(
          id: try restore(record.key), capacity: Capacity(count: record.limit),
          closed: record.closed, items: items))
    } catch {
      return .fail(UseCaseError("invalid key"))
    }
  }

  func toRepresentation(_ model: Batch) -> BatchRecord {
    BatchRecord(
      key: model.id.value, limit: model.capacity.count, closed: model.closed,
      items: model.items.map { .init(key: $0.id.value, size: $0.size) })
  }
}
