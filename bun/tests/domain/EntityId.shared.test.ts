import { expect } from "bun:test"
import { EntityId } from "../../src/index"
import { sharedCases } from "../shared"

type Scenario = { id: string } & (
  | { operation: "generate" }
  | {
      operation: "compare"
      left: string | number
      right: string | number
      text: string
      equal: boolean
    }
  | { operation: "reject"; input: number }
)

sharedCases<Scenario>("entity-id", (scenario) => {
  switch (scenario.operation) {
    case "generate": {
      const generated = new EntityId()
      expect(String(generated)).not.toBe("")
      expect(generated.equals(new EntityId(String(generated)))).toBe(true)
      break
    }
    case "compare": {
      const left = new EntityId(scenario.left)
      const right = new EntityId(scenario.right)
      expect(left.value).toBe(scenario.left)
      expect(right.value).toBe(scenario.right)
      expect(left.equals(left)).toBe(true)
      expect(left.equals(right)).toBe(scenario.equal)
      expect(right.equals(left)).toBe(scenario.equal)
      expect(String(left)).toBe(scenario.text)
      break
    }
    case "reject":
      expect(() => new EntityId(scenario.input)).toThrow(RangeError)
      break
    default:
      throw new Error("Unknown EntityId operation")
  }
})
