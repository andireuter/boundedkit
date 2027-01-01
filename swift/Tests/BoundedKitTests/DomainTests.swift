import BoundedKit
import Testing

@Test("Identity survives state changes and comparisons through the entity base")
func identitySemantics() {
  class Counter: Entity {
    var size = 0
  }

  final class AdjustedCounter: Counter {}

  let id = EntityId()
  let a = Counter(id: id)
  let b = Counter(id: id)
  let c: Entity = Counter(id: id)
  a.size += 1
  #expect(a.id == id)
  #expect(a == b && b == c && a == c)
  #expect(a != AdjustedCounter(id: id))
  #expect(!a.equals(nil))
}

@Test("Input and returned collections are independent of aggregate state")
func collectionIsolation() {
  var items = [Item(size: 2)]
  let root = Batch(id: EntityId(), items: items)
  items.removeAll()
  var copy = root.items
  copy.removeAll()
  #expect(root.items.map(\.size) == [2])
}

@Test("Value equality includes nested ordered collections")
func orderedValues() {
  struct Limits: ValueObject {
    let limits: [Capacity]
  }

  let first = Capacity(count: 10)
  let second = Capacity(count: 5)
  let a = Limits(limits: [first, second])
  let b = Limits(limits: [first, second])
  let c = Limits(limits: [first, second])
  #expect(a == b && b == c && a == c)
  #expect(a != Limits(limits: [second, first]))
  #expect(a != Limits(limits: [first]))
  #expect(!a.equals(nil))
}
