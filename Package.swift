// swift-tools-version: 6.0

import PackageDescription

let package = Package(
  name: "BoundedKit",
  platforms: [
    .iOS(.v16),
    .macOS(.v13),
    .tvOS(.v16),
    .watchOS(.v9),
    .visionOS(.v1),
  ],
  products: [
    .library(name: "BoundedKit", targets: ["BoundedKit"])
  ],
  targets: [
    .target(name: "BoundedKit", path: "swift/Sources/BoundedKit"),
    .testTarget(
      name: "BoundedKitTests",
      dependencies: ["BoundedKit"],
      path: "swift/Tests/BoundedKitTests"
    ),
  ],
  swiftLanguageModes: [.v6]
)
