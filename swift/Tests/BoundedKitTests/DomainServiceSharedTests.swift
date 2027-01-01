import Testing

private struct Scenario: SharedScenario {
  let id: String
  let operation: String
  let items: Int
  let minutes: Double
  let rate: Double

  func verify() throws {
    try #require(operation == "estimate")
    let calculator = Throughput()
    try #require(calculator.estimate(items: items, minutes: minutes) == rate)
    try #require(calculator.estimate(items: items, minutes: minutes) == rate)
  }
}

@Test("DomainService v1 shared cases")
func domainServiceContract() async throws {
  try await verifyCases("domain-service", Scenario.self)
}
