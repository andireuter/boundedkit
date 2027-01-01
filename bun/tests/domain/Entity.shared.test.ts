import { expect } from "bun:test"
import { Item, Revision } from "../../mocks/models"
import { type Entity, EntityId } from "../../src/index"
import { sharedCases } from "../shared"

type Snapshot = {
  kind: "item" | "revision"
  key: string | number
  size: number
}
type Scenario = { id: string } & (
  | { operation: "generate" }
  | { operation: "compare"; left: Snapshot; right: Snapshot; equal: boolean }
)

function restore(input: Snapshot): Entity {
  const id = new EntityId(input.key)
  switch (input.kind) {
    case "item":
      return new Item(input.size, id)
    case "revision":
      return new Revision(input.size, id)
    default:
      throw new Error("Unknown entity kind")
  }
}

sharedCases<Scenario>("entity", (scenario) => {
  switch (scenario.operation) {
    case "generate": {
      const item = new Item(2)
      const snapshot = new Item(3, item.id)
      expect(item.equals(snapshot)).toBe(true)
      break
    }
    case "compare": {
      const a = restore(scenario.left)
      const b = restore(scenario.right)
      expect(a).not.toBe(b)
      expect(a.id.value).toBe(scenario.left.key)
      expect(b.id.value).toBe(scenario.right.key)
      expect(a.equals(a)).toBe(true)
      expect(a.equals(b)).toBe(scenario.equal)
      expect(b.equals(a)).toBe(scenario.equal)
      break
    }
    default:
      throw new Error("Unknown entity operation")
  }
})
