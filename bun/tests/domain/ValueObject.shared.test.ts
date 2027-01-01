import { expect } from "bun:test"
import { Label, Offset, Settings, Capacity } from "../../mocks/models"
import type { ValueObject } from "../../src/index"
import { sharedCases } from "../shared"

type Input =
  | { kind: "capacity" | "offset"; count: number }
  | { kind: "label"; label: string }
  | { kind: "settings"; count: number; label: string }

type Scenario = {
  id: string
  operation: "compare"
  left: Input
  right: Input
  equal: boolean
}

function value(input: Input): ValueObject {
  switch (input.kind) {
    case "capacity":
      return new Capacity(input.count)
    case "offset":
      return new Offset(input.count)
    case "label":
      return new Label(input.label)
    case "settings":
      return new Settings(new Capacity(input.count), new Label(input.label))
    default:
      throw new Error("Unknown value kind")
  }
}

sharedCases<Scenario>("value-object", (scenario) => {
  if (scenario.operation !== "compare")
    throw new Error("Unknown value operation")
  const left = value(scenario.left)
  const right = value(scenario.right)
  expect(left).not.toBe(right)
  expect(left.equals(left)).toBe(true)
  expect(left.equals(right)).toBe(scenario.equal)
  expect(right.equals(left)).toBe(scenario.equal)
})
