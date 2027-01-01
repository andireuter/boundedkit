import BoundedKit

struct PossessionRecord {
  struct Event {
    let id: EntityId.Value
    let playerId: String
    let playType: String
    let points: Int
    let zone: String
  }

  let id: EntityId.Value
  let teamId: String
  let quarter: Int
  let seconds: Int
  let closed: Bool
  let events: [Event]
}

struct PossessionMapper: Mapper {
  private func restore(_ key: EntityId.Value) throws -> EntityId {
    switch key {
    case .string(let value): EntityId(value)
    case .integer(let value): try EntityId(value)
    }
  }

  func toRepresentation(_ model: Possession) -> PossessionRecord {
    PossessionRecord(
      id: model.id.value, teamId: model.teamId, quarter: model.quarter,
      seconds: model.clock.seconds, closed: model.closed,
      events: model.events.map { event in
        .init(
          id: event.id.value, playerId: event.playerId, playType: event.playType.rawValue,
          points: event.points, zone: event.zone.value)
      })
  }

  func toDomain(_ record: PossessionRecord) -> Result<Possession, any Error> {
    Result {
      let events = try record.events.map { entry in
        guard let type = PlayType(rawValue: entry.playType) else {
          throw BasketballError.invalidEvent
        }
        return try PlayEvent(
          playerId: entry.playerId, playType: type, points: entry.points,
          zone: CourtZone(entry.zone), id: restore(entry.id))
      }
      return try Possession(
        id: restore(record.id), teamId: record.teamId, quarter: record.quarter,
        clock: ShotClock(record.seconds), events: events, closed: record.closed)
    }
  }
}

final class InMemoryPossessionRepository: PossessionRepository {
  private var values: [EntityId: Possession] = [:]

  func findById(_ id: EntityId) async -> Possession? {
    values[id]
  }

  func save(_ possession: Possession) async {
    values[possession.id] = possession
  }
}
