import BoundedKit
import Foundation
import Testing

private struct Fixture<Scenario: Decodable>: Decodable {
  let cases: [Scenario]
}

protocol SharedScenario: Decodable {
  var id: String { get }

  func verify() async throws
}

enum Layer: String {
  case domain, application, infrastructure
}

func verifyCases<Scenario: SharedScenario>(
  _ feature: String, _ type: Scenario.Type, layer: Layer = .domain
) async throws {
  let fixture = URL(fileURLWithPath: #filePath)
    .deletingLastPathComponent()
    .appendingPathComponent("../../../spec/\(layer.rawValue)/v1/tests/\(feature).yaml")
  let cases = try JSONDecoder().decode(Fixture<Scenario>.self, from: Data(contentsOf: fixture))
    .cases
  try #require(!cases.isEmpty)
  let report = ProcessInfo.processInfo.environment["BOUNDEDKIT_PARITY"] == "1"

  for scenario in cases {
    try await scenario.verify()
    if report {
      print("BOUNDEDKIT_CASE \(scenario.id)")
    }
  }
}

enum IdentifierInput: Decodable {
  case string(String)
  case integer(Int64)

  init(from decoder: any Decoder) throws {
    let container = try decoder.singleValueContainer()
    if let number = try? container.decode(Int64.self) {
      self = .integer(number)
    } else {
      self = .string(try container.decode(String.self))
    }
  }

  func restore() throws -> EntityId {
    switch self {
    case .string(let value):
      let id = EntityId(value)
      try #require(id.value == .string(value))
      return id
    case .integer(let value):
      let id = try EntityId(value)
      try #require(id.value == .integer(value))
      return id
    }
  }
}
