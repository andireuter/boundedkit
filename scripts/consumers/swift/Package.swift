// swift-tools-version: 6.0

import PackageDescription

let package = Package(
  name: "Consumer",
  platforms: [.macOS(.v13)],
  dependencies: [.package(name: "BoundedKit", path: "../../..")],
  targets: [
    .executableTarget(
      name: "Consumer",
      dependencies: [.product(name: "BoundedKit", package: "BoundedKit")]
    )
  ]
)
