import {
  EntityId,
  Result,
  type UseCase,
  UseCaseError,
  ValidationDecorator,
  type Validator,
} from "@andireuter/boundedkit"
import {
  CourtZone,
  PlayEvent,
  type PlayType,
  Possession,
  type PossessionRepository,
  ShotClock,
} from "./domain.js"

export interface RegisterPlayDTO {
  possessionId: string
  teamId: string
  quarter: number
  playerId: string
  playType: PlayType
  points: number
  courtZone: string
  shotClockSeconds: number
}

class RegisterPlayValidator implements Validator<RegisterPlayDTO> {
  validate(input: RegisterPlayDTO) {
    if (
      !input.possessionId.trim() ||
      !input.teamId.trim() ||
      !input.playerId.trim()
    ) {
      return Result.fail(new UseCaseError("Missing identifier"))
    }
    return Result.ok()
  }
}

export class RegisterPlayUseCase implements UseCase<
  RegisterPlayDTO,
  Possession,
  Error
> {
  readonly #rules = new ValidationDecorator<RegisterPlayDTO>().add(
    new RegisterPlayValidator(),
  )

  constructor(private readonly repository: PossessionRepository) {}

  async execute(input: RegisterPlayDTO): Promise<Result<Possession>> {
    const checked = this.#rules.validate(input)
    if (checked.isFailure) return checked

    const id = new EntityId(input.possessionId)
    const previous = await this.repository.findById(id)
    if (
      previous &&
      (previous.teamId !== input.teamId || previous.quarter !== input.quarter)
    ) {
      return Result.fail(new UseCaseError("Possession mismatch"))
    }

    let updated: Possession
    try {
      const clock = new ShotClock(input.shotClockSeconds)
      const current =
        previous ?? new Possession(id, input.teamId, input.quarter, clock)
      const event = new PlayEvent(
        input.playerId,
        input.playType,
        input.points,
        new CourtZone(input.courtZone),
      )
      updated = current.registering(event, clock)
    } catch (error) {
      if (error instanceof RangeError) return Result.fail(error)
      throw error
    }
    await this.repository.save(updated)
    return Result.ok(updated)
  }
}
