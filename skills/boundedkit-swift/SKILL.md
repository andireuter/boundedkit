---
name: boundedkit-swift
description: Integrate BoundedKit into a Swift 6 project with SwiftPM, implement or test its domain types and use cases, or adapt the standalone Swift example.
---

# BoundedKit for Swift

Use the shared `boundedkit` skill for modeling decisions. Inspect
`Package.swift` and the target's isolation requirements. For a sibling
checkout, add `.package(path: "../boundedkit")` to the package dependencies
and `.product(name: "BoundedKit", package: "boundedkit")` to the target
dependencies. The manifest lives at the checkout root. Check deployment
targets against macOS 13, iOS 16, tvOS 16, watchOS 9 or visionOS 1.
Import BoundedKit where the standard Result factories are used.

Swift-only projects need just SwiftPM. For a separate Bun consumer in the
same workspace, check its `package.json` and preserve any existing version.
Run `bun add @andireuter/boundedkit` in that consumer only if the dependency
is missing. Bun uses [npmjs.com](https://www.npmjs.com/package/@andireuter/boundedkit)
by default without authentication.

- Make concrete entities and aggregate roots final. Initialize stored
  properties before `super.init(id:)`. Use an existing EntityId when
  rehydrating. Handle the throwing integer initializer and preserve both
  cases of `EntityId.Value` across mapping.
- Use immutable structs conforming to ValueObject. Check that synthesized
  equality includes exactly the defining fields. Add checked Sendable
  where possible. Keep open class hierarchies and mutable validation
  decorators within an isolation boundary.
- Implement `UseCase` with `execute(_:) async -> Result<Output, Failure>`.
  For a command without input use a Void parameter and call `execute()`.
  Use the standard Swift.Result with `.ok(value)`, `.ok()` or `.fail(error)`.
- Compose synchronous Validator implementations with
  `ValidationDecorator<Input, Failure>().add(validator: rule)`. Use Void
  success and preserve typed errors. UseCaseError carries a message when
  no domain-specific error is required.
- Implement Mapper with `toDomain(_:)` returning a typed Result and
  `toRepresentation(_:)` projecting the record. Keep I/O in an adapter.
- Use Swift Testing against the public product. Check immutable snapshots,
  rejection without saving and restoration of child IDs.

## Optional example

From this skill directory, copy the example to a new directory beside
the `boundedkit` checkout. For a different layout, adjust the dependency
path in the copied manifest before running the example.

```sh
scripts/copy_templates.sh /path/to/swift-example
swift run --package-path /path/to/swift-example Example
```

Read [the domain](assets/templates/Sources/Example/Domain.swift) and
[the use case](assets/templates/Sources/Example/Application.swift) when
adapting this pattern. Copying never replaces an existing directory.
