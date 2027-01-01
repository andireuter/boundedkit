import type { EntityId } from "../src/index"
import type { Batch } from "./models"

export interface BatchRepository {
  findById(id: EntityId): Promise<Batch | undefined>

  save(batch: Batch): Promise<void>
}

export class InMemoryBatchRepository implements BatchRepository {
  readonly #snapshots = new Map<EntityId["value"], Batch>()

  async findById(id: EntityId) {
    return this.#snapshots.get(id.value)
  }

  async save(batch: Batch) {
    this.#snapshots.set(batch.id.value, batch)
  }
}
