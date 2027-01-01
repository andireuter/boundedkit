import { expect, test } from "bun:test"
import { EntityId } from "../../src/index"

test("identifiers are frozen and reject lookalikes", () => {
  const id = new EntityId("item")
  expect(Object.isFrozen(id)).toBe(true)
  expect(Reflect.set(id, "value", 42)).toBe(false)
  expect(id.equals({ value: "item" })).toBe(false)
  expect(id.equals(null)).toBe(false)
})

test("equality is transitive across restorations", () => {
  const original = new EntityId("🔑")
  const copy = new EntityId(original.value)
  const restored = new EntityId(copy.value)
  expect(original.equals(copy) && copy.equals(restored)).toBe(true)
  expect(original.equals(restored)).toBe(true)
})

test("reject unsupported JavaScript inputs instead of generating IDs", () => {
  for (const value of [0.5, Number.NaN, Infinity, -Infinity]) {
    expect(() => new EntityId(value)).toThrow(RangeError)
  }

  for (const value of [null, true, {}, 1n, "\uD800"]) {
    expect(() => Reflect.construct(EntityId, [value])).toThrow(TypeError)
  }
})
