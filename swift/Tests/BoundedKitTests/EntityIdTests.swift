import BoundedKit
import Testing

@Suite("EntityId")
struct EntityIdTests {
  @Test("Equal identifiers share a hash and can cross isolation boundaries")
  func hashAndSendability() async throws {
    let original = EntityId("item")
    let copy = await Task.detached { original }.value
    let restored = EntityId(copy.description)
    let integer = try EntityId(UInt8(7))
    let ids: Set = [original, copy, restored, integer, EntityId("7")]

    #expect(original == copy && copy == restored)
    #expect(original == restored)
    #expect(ids.count == 3)
    #expect(integer.value == .integer(7))
  }

  @Test("Rejects unsigned integers that cannot fit in signed storage")
  func unsignedOverflow() {
    #expect(throws: EntityId.ValidationError.integerOutOfRange) {
      try EntityId(UInt64.max)
    }
  }
}
