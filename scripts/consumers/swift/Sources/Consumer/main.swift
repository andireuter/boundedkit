import BoundedKit

let batchID = EntityId("batch-1")
let restored = EntityId(batchID.description)
let number = try EntityId(7)
precondition(batchID == restored)
precondition(number != EntityId("7"))
precondition(number.value == .integer(7))

struct Capacity: ValueObject, Sendable {
  let count: Int
}

final class Batch: AggregateRoot {
  let capacity: Capacity

  init(capacity: Capacity, id: EntityId) {
    self.capacity = capacity
    super.init(id: id)
  }
}

final class Item: Entity {}

let root = Batch(capacity: Capacity(count: 24), id: batchID)
let updated = Batch(capacity: Capacity(count: 14), id: root.id)
let item = Item(id: root.id)
precondition(root == updated)
precondition(!root.equals(item))
precondition(root.capacity != updated.capacity)
precondition(root.capacity.equals(Capacity(count: 24)))

enum InputError: Error {
  case full
}

let size: Result<Int, InputError> = .ok(0)
let completion: Result<Void, InputError> = .ok()
let failure: Result<Int, InputError> = .fail(.full)
precondition(size == .success(0))
precondition(failure == .failure(.full))
try completion.get()

struct Positive: Validator {
  func validate(_ input: Int) -> Result<Void, UseCaseError> {
    input >= 0 ? .ok() : .fail(UseCaseError("invalid"))
  }
}

struct CapacityMapper: Mapper {
  func toDomain(_ count: Int) -> Result<Capacity, UseCaseError> {
    let rules = ValidationDecorator<Int, UseCaseError>().add(validator: Positive())
    return rules.validate(count).map { Capacity(count: count) }
  }

  func toRepresentation(_ model: Capacity) -> Int {
    model.count
  }
}

struct Load: UseCase {
  func execute(_ input: Int) async -> Result<Capacity, UseCaseError> {
    CapacityMapper().toDomain(input)
  }
}

let loaded = try await Load().execute(8).get()
let rejected = await Load().execute(-1)
precondition(CapacityMapper().toRepresentation(loaded) == 8)
precondition(rejected == .failure(UseCaseError("invalid")))
