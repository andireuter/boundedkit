import BoundedKit

@main
struct Demo {
  static func main() async throws {
    try await showPossession()
  }

  private static func showPossession() async throws {
    let repository = InMemoryPossessionRepository()
    let register = RegisterPlayUseCase(repository: repository)
    let request = RegisterPlayDTO(
      possessionId: "possession-7", teamId: "home", quarter: 1,
      playerId: "guard-11", playType: .cut, points: 2, courtZone: "paint", shotClockSeconds: 14)
    let first = try await register.execute(request).get()
    let next = try await register.execute(
      RegisterPlayDTO(
        possessionId: "possession-7", teamId: "home", quarter: 1,
        playerId: "forward-22", playType: .cut, points: 3, courtZone: "corner-three",
        shotClockSeconds: 6)
    ).get()
    print("Same possession", first == next)
    print("Same clock", first.clock == next.clock)
    print("Points before and after", first.totalPoints, next.totalPoints)

    let closed = try next.closing()
    await repository.save(closed)
    if case .failure(let error) = await register.execute(request) {
      print("Registration rejected", error)
    }

    let mapper = PossessionMapper()
    let restored = try mapper.toDomain(mapper.toRepresentation(closed)).get()
    print("Restored events", restored.events.count)
    print("Pace over 48 minutes", PaceCalculator().estimate(possessions: 25, minutes: 12))
  }
}
