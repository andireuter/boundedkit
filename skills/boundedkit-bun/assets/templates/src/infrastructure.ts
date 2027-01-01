import { EntityId, type Mapper, Result } from "@andireuter/boundedkit"
import {
  CourtZone,
  PlayEvent,
  type PlayType,
  Possession,
  type PossessionRepository,
  ShotClock,
} from "./domain.js"

interface PossessionRecord {
  id: string | number
  teamId: string
  quarter: number
  seconds: number
  closed: boolean
  events: {
    id: string | number
    playerId: string
    playType: PlayType
    points: number
    zone: string
  }[]
}

export class PossessionMapper implements Mapper<Possession, PossessionRecord> {
  toRepresentation(model: Possession): PossessionRecord {
    return {
      id: model.id.value,
      teamId: model.teamId,
      quarter: model.quarter,
      seconds: model.clock.seconds,
      closed: model.closed,
      events: model.events.map((event) => ({
        id: event.id.value,
        playerId: event.playerId,
        playType: event.playType,
        points: event.points,
        zone: event.zone.value,
      })),
    }
  }

  toDomain(record: PossessionRecord): Result<Possession> {
    try {
      const events = record.events.map(
        (event) =>
          new PlayEvent(
            event.playerId,
            event.playType,
            event.points,
            new CourtZone(event.zone),
            new EntityId(event.id),
          ),
      )
      return Result.ok(
        new Possession(
          new EntityId(record.id),
          record.teamId,
          record.quarter,
          new ShotClock(record.seconds),
          events,
          record.closed,
        ),
      )
    } catch (error) {
      if (error instanceof RangeError || error instanceof TypeError)
        return Result.fail(error)
      throw error
    }
  }
}

export class InMemoryPossessionRepository implements PossessionRepository {
  readonly #values = new Map<string | number, Possession>()

  async findById(id: EntityId) {
    return this.#values.get(id.value)
  }

  async save(possession: Possession) {
    this.#values.set(possession.id.value, possession)
  }
}
