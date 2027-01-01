import {
  AggregateRoot,
  Entity,
  EntityId,
  ValueObject,
} from "@andireuter/boundedkit"

export class ShotClock extends ValueObject {
  constructor(readonly seconds: number) {
    super()
    if (!Number.isInteger(seconds) || seconds < 0 || seconds > 24) {
      throw new RangeError("Invalid shot clock")
    }
    Object.freeze(this)
  }

  protected override sameValue(other: this) {
    return this.seconds === other.seconds
  }
}

export class CourtZone extends ValueObject {
  readonly value: string

  constructor(label: string) {
    super()
    this.value = label.trim().toLowerCase()
    if (
      !["paint", "midrange", "corner-three", "top-three"].includes(this.value)
    ) {
      throw new RangeError("Invalid court zone")
    }
    Object.freeze(this)
  }

  protected override sameValue(other: this) {
    return this.value === other.value
  }
}

export type PlayType = "cut" | "pick-and-roll" | "fast-break" | "turnover"

export class PlayEvent extends Entity {
  constructor(
    readonly playerId: string,
    readonly playType: PlayType,
    readonly points: number,
    readonly zone: CourtZone,
    id = new EntityId(),
  ) {
    super(id)
    if (
      !playerId.trim() ||
      !Number.isInteger(points) ||
      points < 0 ||
      points > 3 ||
      (playType === "turnover" && points !== 0)
    ) {
      throw new RangeError("Invalid play event")
    }
    Object.freeze(this)
  }
}

export class Possession extends AggregateRoot {
  readonly events: readonly PlayEvent[]

  constructor(
    id: EntityId,
    readonly teamId: string,
    readonly quarter: number,
    readonly clock: ShotClock,
    events: readonly PlayEvent[] = [],
    readonly closed = false,
  ) {
    super(id)
    if (
      !teamId.trim() ||
      !Number.isInteger(quarter) ||
      quarter < 1 ||
      quarter > 4 ||
      (closed && events.length === 0)
    ) {
      throw new RangeError("Invalid possession")
    }
    this.events = Object.freeze([...events])
    Object.freeze(this)
  }

  get totalPoints() {
    return this.events.reduce((sum, event) => sum + event.points, 0)
  }

  registering(event: PlayEvent, clock: ShotClock): Possession {
    if (this.closed) throw new RangeError("Possession closed")
    if (clock.seconds === 0) throw new RangeError("Clock expired")
    return new Possession(this.id, this.teamId, this.quarter, clock, [
      ...this.events,
      event,
    ])
  }

  closing(): Possession {
    if (!this.events.length) throw new RangeError("Empty possession")
    return new Possession(
      this.id,
      this.teamId,
      this.quarter,
      this.clock,
      this.events,
      true,
    )
  }
}

export class PaceCalculator {
  estimate(possessions: number, minutes: number) {
    return minutes > 0 && possessions >= 0 ? (possessions / minutes) * 48 : 0
  }
}

export interface PossessionRepository {
  findById(id: EntityId): Promise<Possession | undefined>

  save(possession: Possession): Promise<void>
}
