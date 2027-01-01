import BoundedKit
import Foundation

enum BasketballError: Error {
  case invalidClock, invalidZone, invalidEvent, invalidPossession
  case closed, expired, empty
}

struct ShotClock: ValueObject, Sendable {
  let seconds: Int

  init(_ seconds: Int) throws {
    guard (0...24).contains(seconds) else { throw BasketballError.invalidClock }
    self.seconds = seconds
  }
}

struct CourtZone: ValueObject, Sendable {
  let value: String

  init(_ label: String) throws {
    let name = label.trimmingCharacters(in: .whitespacesAndNewlines).lowercased()
    guard ["paint", "midrange", "corner-three", "top-three"].contains(name) else {
      throw BasketballError.invalidZone
    }
    value = name
  }
}

enum PlayType: String, Sendable {
  case cut, turnover
  case fastBreak = "fast-break"
  case pickAndRoll = "pick-and-roll"
}

final class PlayEvent: Entity {
  let playerId: String
  let playType: PlayType
  let points: Int
  let zone: CourtZone

  init(
    playerId: String, playType: PlayType, points: Int, zone: CourtZone, id: EntityId = EntityId()
  ) throws {
    guard !playerId.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty,
      (0...3).contains(points), playType != .turnover || points == 0
    else { throw BasketballError.invalidEvent }
    self.playerId = playerId
    self.playType = playType
    self.points = points
    self.zone = zone
    super.init(id: id)
  }
}

final class Possession: AggregateRoot {
  let teamId: String
  let quarter: Int
  let clock: ShotClock
  let events: [PlayEvent]
  let closed: Bool

  var totalPoints: Int { events.reduce(0) { $0 + $1.points } }

  init(
    id: EntityId, teamId: String, quarter: Int, clock: ShotClock, events: [PlayEvent] = [],
    closed: Bool = false
  ) throws {
    guard !teamId.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty,
      (1...4).contains(quarter), !closed || !events.isEmpty
    else { throw BasketballError.invalidPossession }
    self.teamId = teamId
    self.quarter = quarter
    self.clock = clock
    self.events = events
    self.closed = closed
    super.init(id: id)
  }

  func registering(_ event: PlayEvent, clock: ShotClock) throws -> Possession {
    guard !closed else { throw BasketballError.closed }
    guard clock.seconds > 0 else { throw BasketballError.expired }
    return try Possession(
      id: id, teamId: teamId, quarter: quarter, clock: clock, events: events + [event])
  }

  func closing() throws -> Possession {
    guard !events.isEmpty else { throw BasketballError.empty }
    return try Possession(
      id: id, teamId: teamId, quarter: quarter, clock: clock, events: events, closed: true)
  }
}

struct PaceCalculator {
  func estimate(possessions: Int, minutes: Double) -> Double {
    guard minutes > 0, possessions >= 0 else { return 0 }
    return Double(possessions) / minutes * 48
  }
}

protocol PossessionRepository {
  func findById(_ id: EntityId) async -> Possession?

  func save(_ possession: Possession) async
}
