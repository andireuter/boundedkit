import { expect, test } from "bun:test"
import { Item, Batch, Capacity } from "../../mocks/models"
import { Entity, EntityId, ValueObject } from "../../src/index"

test("ID stays fixed while state changes, even for JavaScript callers", () => {
  class Counter extends Entity {
    size = 0
  }
  class AdjustedCounter extends Counter {}

  const id = new EntityId()
  const a = new Counter(id)
  const b = new Counter(id)
  const c = new Counter(id)
  a.size++
  expect(Reflect.set(a, "id", new EntityId())).toBe(false)
  expect(Reflect.deleteProperty(a, "id")).toBe(false)
  expect(a.id).toBe(id)
  expect(a.equals(b) && b.equals(c) && a.equals(c)).toBe(true)
  expect(a.equals(new AdjustedCounter(id))).toBe(false)
  expect(a.equals({ id })).toBe(false)
  expect(a.equals(null)).toBe(false)
  expect(() => Reflect.construct(Counter, ["wrong"])).toThrow(TypeError)
})

test("neither input aliases nor returned collections can mutate a batch", () => {
  const items = [new Item(2)]
  const root = new Batch(new EntityId(), new Capacity(12), false, items)
  items.length = 0
  expect(Reflect.set(root.items, "length", 0)).toBe(false)
  expect(Reflect.set(root.items[0]!, "size", 3)).toBe(false)
  expect(root.items.map((item) => item.size)).toEqual([2])
})

test("value equality uses domain fields, including private and ordered values", () => {
  class Sequence extends ValueObject {
    readonly #limits: readonly Capacity[]

    constructor(...count: number[]) {
      super()
      this.#limits = count.map((value) => new Capacity(value))
    }

    protected override sameValue(other: this) {
      return (
        this.#limits.length === other.#limits.length &&
        this.#limits.every((capacity, i) => capacity.equals(other.#limits[i]))
      )
    }
  }
  class OtherSequence extends Sequence {}

  const a = new Sequence(10, 5)
  const b = new Sequence(10, 5)
  const c = new Sequence(10, 5)
  expect(a.equals(b) && b.equals(c) && a.equals(c)).toBe(true)
  expect(a.equals(new OtherSequence(10, 5))).toBe(false)
  expect(a.equals(new Sequence(5, 10))).toBe(false)
  expect(a.equals(new Sequence(10))).toBe(false)
  expect(a.equals(null)).toBe(false)
  expect(a.equals({})).toBe(false)
})
