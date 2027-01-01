import { RegisterPlayUseCase, type RegisterPlayDTO } from "./application.js"
import { PaceCalculator } from "./domain.js"
import {
  InMemoryPossessionRepository,
  PossessionMapper,
} from "./infrastructure.js"

const repository = new InMemoryPossessionRepository()
const register = new RegisterPlayUseCase(repository)
const request: RegisterPlayDTO = {
  possessionId: "possession-7",
  teamId: "home",
  quarter: 1,
  playerId: "guard-11",
  playType: "cut",
  points: 2,
  courtZone: "paint",
  shotClockSeconds: 14,
}
const first = await register.execute(request)
if (first.isFailure) throw first.error
const next = await register.execute({
  ...request,
  playerId: "forward-22",
  points: 3,
  courtZone: "corner-three",
  shotClockSeconds: 6,
})
if (next.isFailure) throw next.error
console.log("Same possession", first.value.equals(next.value))
console.log("Same clock", first.value.clock.equals(next.value.clock))
console.log(
  "Points before and after",
  first.value.totalPoints,
  next.value.totalPoints,
)

const closed = next.value.closing()
await repository.save(closed)
const rejected = await register.execute(request)
if (rejected.isFailure) console.log(rejected.error.message)

const mapper = new PossessionMapper()
const restored = mapper.toDomain(mapper.toRepresentation(closed))
if (restored.isFailure) throw restored.error
console.log("Restored events", restored.value.events.length)
console.log("Pace over 48 minutes", new PaceCalculator().estimate(25, 12))
