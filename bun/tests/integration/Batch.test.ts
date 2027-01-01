import { expect } from "bun:test"
import {
  Result,
  type UseCase,
  UseCaseError,
  ValidationDecorator,
} from "../../src/index"
import { BatchMapper, type BatchRecord } from "../../mocks/BatchMapper"
import { type Batch, Item } from "../../mocks/models"
import { sharedCases } from "../shared"

class Store {
  reads = 0
  writes = 0

  constructor(public record: BatchRecord) {}

  async read() {
    this.reads++
    return this.record
  }

  async write(record: BatchRecord) {
    this.writes++
    this.record = record
  }
}

class Append implements UseCase<number, Batch, Error> {
  readonly #mapper = new BatchMapper()
  readonly #rules = new ValidationDecorator<number>().add({
    validate: (size) =>
      size < 0 ? Result.fail(new UseCaseError("negative size")) : Result.ok(),
  })

  constructor(private readonly store: Store) {}

  async execute(size: number): Promise<Result<Batch>> {
    const checked = this.#rules.validate(size)
    if (checked.isFailure) return checked

    const restored = this.#mapper.toDomain(await this.store.read())
    if (restored.isFailure) return restored

    const updated = restored.value.appending(new Item(size))
    if (typeof updated === "string")
      return Result.fail(new UseCaseError(updated))

    await this.store.write(this.#mapper.toRepresentation(updated))
    return Result.ok(updated)
  }
}

interface Scenario {
  id: string
  operation: string
  limit: number
  closed: boolean
  sizes: number[]
  add: number
  reads: number
  writes: number
  after: number[]
  failure?: string
}

sharedCases<Scenario>(
  "batch-integration",
  async (scenario) => {
    expect(scenario.operation).toBe("append")
    const original = {
      key: "",
      limit: scenario.limit,
      closed: scenario.closed,
      items: scenario.sizes.map((size, key) => ({ size, key })),
    }
    const store = new Store(original)
    const outcome = await new Append(store).execute(scenario.add)
    expect(store.reads).toBe(scenario.reads)
    expect(store.writes).toBe(scenario.writes)
    expect(store.record.items.map((item) => item.size)).toEqual(scenario.after)
    expect(original.items.map((item) => item.size)).toEqual(scenario.sizes)

    if (outcome.isFailure) {
      expect(outcome.error.message).toBe(scenario.failure!)
      expect(store.record).toBe(original)
    } else {
      expect(scenario.failure).toBeUndefined()
      expect(outcome.value.id.value).toBe(original.key)
      expect(store.record).toEqual(
        new BatchMapper().toRepresentation(outcome.value),
      )
      expect(store.record.items.slice(0, -1)).toEqual(original.items)
    }
  },
  "application",
)
