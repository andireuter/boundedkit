import { EntityId, type Mapper, Result } from "../src/index"
import { Batch, Capacity, Item } from "./models"

export interface BatchRecord {
  key: string | number
  limit: number
  closed: boolean
  items: { key: string | number; size: number }[]
}

export class BatchMapper implements Mapper<Batch, BatchRecord> {
  toDomain(record: BatchRecord): Result<Batch> {
    if (record.limit < 0) return Result.fail(new RangeError("negative limit"))
    try {
      const items = record.items.map(
        ({ key, size }) => new Item(size, new EntityId(key)),
      )
      return Result.ok(
        new Batch(
          new EntityId(record.key),
          new Capacity(record.limit),
          record.closed,
          items,
        ),
      )
    } catch (error) {
      if (error instanceof RangeError || error instanceof TypeError) {
        return Result.fail(new RangeError("invalid key"))
      }
      throw error
    }
  }

  toRepresentation(batch: Batch): BatchRecord {
    return {
      key: batch.id.value,
      limit: batch.capacity.count,
      closed: batch.closed,
      items: batch.items.map((item) => ({
        key: item.id.value,
        size: item.size,
      })),
    }
  }
}
