import { expect } from "bun:test"
import { Item, Batch, Capacity } from "../../mocks/models"
import { AggregateRoot, type Entity, EntityId } from "../../src/index"
import { sharedCases } from "../shared"

type Scenario = { id: string } & (
  | {
      operation: "compare"
      left: string
      right: string
      kind: "batch" | "item"
      equal: boolean
    }
  | {
      operation: "append"
      key: string | number
      count: number
      closed: boolean
      sizes: number[]
      add: number
      outcome: "accepted" | "closed" | "full"
      sizesAfter: number[]
    }
)

sharedCases<Scenario>("aggregate-root", (scenario) => {
  switch (scenario.operation) {
    case "compare": {
      if (scenario.kind !== "batch" && scenario.kind !== "item") {
        throw new Error("Unknown root comparison kind")
      }
      const root: Entity = new Batch(new EntityId(scenario.left))
      const id = new EntityId(scenario.right)
      const other: Entity =
        scenario.kind === "batch" ? new Batch(id) : new Item(2, id)
      expect(root).toBeInstanceOf(AggregateRoot)
      expect(other instanceof AggregateRoot).toBe(scenario.kind === "batch")
      expect(root.equals(other)).toBe(scenario.equal)
      expect(other.equals(root)).toBe(scenario.equal)
      break
    }
    case "append": {
      const original = new Batch(
        new EntityId(scenario.key),
        new Capacity(scenario.count),
        scenario.closed,
        scenario.sizes.map((size) => new Item(size)),
      )
      const result = original.appending(new Item(scenario.add))
      expect(original.items.map((item) => item.size)).toEqual(scenario.sizes)
      expect(original.id.value).toBe(scenario.key)
      expect(original.capacity.count).toBe(scenario.count)
      expect(original.closed).toBe(scenario.closed)
      if (result instanceof Batch) {
        expect(scenario.outcome).toBe("accepted")
        expect(result).not.toBe(original)
        expect(result.equals(original)).toBe(true)
        expect(result.id.equals(original.id)).toBe(true)
      } else {
        expect(scenario.outcome).toBe(result)
      }
      const current = result instanceof Batch ? result : original
      expect(current.items.map((item) => item.size)).toEqual(
        scenario.sizesAfter,
      )
      break
    }
    default:
      throw new Error("Unknown root operation")
  }
})
