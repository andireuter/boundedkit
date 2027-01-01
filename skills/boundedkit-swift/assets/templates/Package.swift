// swift-tools-version: 6.0

import PackageDescription

let package = Package(
  name: "Example",
  platforms: [.macOS(.v13)],
  dependencies: [.package(path: "../boundedkit")],
  targets: [
    .executableTarget(
      name: "Example",
      dependencies: [.product(name: "BoundedKit", package: "boundedkit")]
    )
  ],
  swiftLanguageModes: [.v6]
)
