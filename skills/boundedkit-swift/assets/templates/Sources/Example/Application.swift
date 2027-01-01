import BoundedKit
import Foundation

struct RegisterPlayDTO: Sendable {
  let possessionId: String
  let teamId: String
  let quarter: Int
  let playerId: String
  let playType: PlayType
  let points: Int
  let courtZone: String
  let shotClockSeconds: Int
}

struct RegisterPlayValidator: Validator {
  func validate(_ input: RegisterPlayDTO) -> Result<Void, UseCaseError> {
    let identifiers = [input.possessionId, input.teamId, input.playerId]
    guard identifiers.allSatisfy({ !$0.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty })
    else {
      return .fail(UseCaseError("Missing identifier"))
    }
    return .ok()
  }
}

struct RegisterPlayUseCase: UseCase {
  let repository: any PossessionRepository
  private let rules = ValidationDecorator<RegisterPlayDTO, UseCaseError>()
    .add(validator: RegisterPlayValidator())

  init(repository: any PossessionRepository) {
    self.repository = repository
  }

  func execute(_ input: RegisterPlayDTO) async -> Result<Possession, any Error> {
    if case .failure(let error) = rules.validate(input) { return .fail(error) }
    let id = EntityId(input.possessionId)
    let previous = await repository.findById(id)
    if let previous, previous.teamId != input.teamId || previous.quarter != input.quarter {
      return .fail(UseCaseError("Possession mismatch"))
    }
    do {
      let clock = try ShotClock(input.shotClockSeconds)
      let current =
        try previous
        ?? Possession(id: id, teamId: input.teamId, quarter: input.quarter, clock: clock)
      let event = try PlayEvent(
        playerId: input.playerId, playType: input.playType,
        points: input.points, zone: CourtZone(input.courtZone))
      let updated = try current.registering(event, clock: clock)
      await repository.save(updated)
      return .ok(updated)
    } catch {
      return .fail(error)
    }
  }
}
