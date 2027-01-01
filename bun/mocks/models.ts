import { AggregateRoot, Entity, type EntityId, ValueObject } from "../src/index"

export class Item extends Entity {
  constructor(
    readonly size: number,
    id?: EntityId,
  ) {
    super(id)
    Object.freeze(this)
  }
}

export class Revision extends Entity {
  constructor(
    readonly size: number,
    id: EntityId,
  ) {
    super(id)
  }
}

export class Capacity extends ValueObject {
  constructor(readonly count: number) {
    super()
    Object.freeze(this)
  }

  protected override sameValue(other: this) {
    return this.count === other.count
  }
}

export class Offset extends ValueObject {
  constructor(readonly count: number) {
    super()
  }

  protected override sameValue(other: this) {
    return this.count === other.count
  }
}

export class Label extends ValueObject {
  constructor(readonly label: string) {
    super()
    Object.freeze(this)
  }

  protected override sameValue(other: this) {
    return this.label === other.label
  }
}

export class Settings extends ValueObject {
  constructor(
    readonly capacity: Capacity,
    readonly label: Label,
  ) {
    super()
    Object.freeze(this)
  }

  protected override sameValue(other: this) {
    return (
      this.capacity.equals(other.capacity) && this.label.equals(other.label)
    )
  }
}

export class Batch extends AggregateRoot {
  readonly items: readonly Item[]

  constructor(
    id: EntityId,
    readonly capacity = new Capacity(24),
    readonly closed = false,
    items: readonly Item[] = [],
  ) {
    super(id)
    this.items = Object.freeze([...items])
    Object.freeze(this)
  }

  appending(item: Item): Batch | "closed" | "full" {
    if (this.closed) return "closed"
    if (this.items.length >= this.capacity.count) return "full"
    return new Batch(this.id, this.capacity, this.closed, [...this.items, item])
  }
}
