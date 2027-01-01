import { expect } from "bun:test"
import { Throughput } from "../../mocks/Throughput"
import { sharedCases } from "../shared"

type Scenario = {
  id: string
  operation: "estimate"
  items: number
  minutes: number
  rate: number
}

sharedCases<Scenario>("domain-service", (scenario) => {
  if (scenario.operation !== "estimate")
    throw new Error("Unknown service operation")
  const calculator = new Throughput()
  const { items, minutes, rate } = scenario
  expect(calculator.estimate(items, minutes)).toBe(rate)
  expect(calculator.estimate(items, minutes)).toBe(rate)
})
