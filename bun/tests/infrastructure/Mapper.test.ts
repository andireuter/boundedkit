import { expect, test } from "bun:test"
import { BatchMapper, type BatchRecord } from "../../mocks/BatchMapper"
import type { Batch } from "../../mocks/models"
import type { Mapper } from "../../src/index"
import { sharedCases } from "../shared"

type Scenario = {
  id: string
  operation: string
  key: string | number
  limit: number
  failure?: string
}
const mapper: Mapper<Batch, BatchRecord> = new BatchMapper()

sharedCases<Scenario>(
  "mapper",
  (scenario) => {
    const record = {
      key: scenario.key,
      limit: scenario.limit,
      closed: false,
      items: [],
    }
    const result = mapper.toDomain(record)
    if (scenario.operation === "reject") {
      expect(result.isFailure).toBe(true)
      expect(result.error?.message).toBe(scenario.failure)
    } else {
      expect(scenario.operation).toBe("round-trip")
      if (result.isFailure) throw result.error
      expect(result.value.id.value).toBe(scenario.key)
      expect(result.value.capacity.count).toBe(scenario.limit)
      expect(mapper.toRepresentation(result.value)).toEqual(record)
    }
  },
  "infrastructure",
)

test("mapping preserves child IDs and isolates external collections", () => {
  const record = {
    key: "",
    limit: 2,
    closed: true,
    items: [{ key: 0, size: 8 }],
  }
  const result = mapper.toDomain(record)
  if (result.isFailure) throw result.error
  const projected = mapper.toRepresentation(result.value)
  expect(projected).toEqual(record)
  projected.items.length = 0
  expect(mapper.toRepresentation(result.value)).toEqual(record)
})
