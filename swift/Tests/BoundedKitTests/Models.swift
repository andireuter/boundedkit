import BoundedKit

final class Item: Entity {
  let size: Int

  init(size: Int, id: EntityId = EntityId()) {
    self.size = size
    super.init(id: id)
  }
}

final class Revision: Entity {
  let size: Int

  init(size: Int, id: EntityId) {
    self.size = size
    super.init(id: id)
  }
}

struct Capacity: ValueObject, Sendable {
  let count: Int
}

struct Offset: ValueObject, Sendable {
  let count: Int
}

struct Label: ValueObject, Sendable {
  let label: String
}

struct Settings: ValueObject, Sendable {
  let capacity: Capacity
  let label: Label
}

final class Batch: AggregateRoot {
  enum Rejection: String, Error {
    case closed, full
  }

  let capacity: Capacity
  let closed: Bool
  let items: [Item]

  init(
    id: EntityId,
    capacity: Capacity = Capacity(count: 24),
    closed: Bool = false,
    items: [Item] = []
  ) {
    self.capacity = capacity
    self.closed = closed
    self.items = items
    super.init(id: id)
  }

  func appending(_ item: Item) throws(Rejection) -> Batch {
    guard !closed else { throw .closed }
    guard items.count < capacity.count else { throw .full }
    return Batch(id: id, capacity: capacity, closed: closed, items: items + [item])
  }
}
