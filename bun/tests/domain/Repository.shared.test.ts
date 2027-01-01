import { expect } from "bun:test"
import { Batch, Capacity } from "../../mocks/models"
import {
  InMemoryBatchRepository,
  type BatchRepository,
} from "../../mocks/BatchRepository"
import { EntityId } from "../../src/index"
import { sharedCases } from "../shared"

type Scenario = {
  id: string
  operation: "lookup"
  writes: { key: string | number; count: number }[]
  query: string | number
  expectedCount: number | null
}

sharedCases<Scenario>("repository", async (scenario) => {
  if (scenario.operation !== "lookup")
    throw new Error("Unknown repository operation")

  const repository: BatchRepository = new InMemoryBatchRepository()
  for (const { key, count } of scenario.writes) {
    await repository.save(new Batch(new EntityId(key), new Capacity(count)))
  }

  const found = await repository.findById(new EntityId(scenario.query))
  if (scenario.expectedCount === null) {
    expect(found).toBeUndefined()
  } else {
    expect(found?.id.value).toBe(scenario.query)
    expect(found?.capacity.count).toBe(scenario.expectedCount)
  }
})
