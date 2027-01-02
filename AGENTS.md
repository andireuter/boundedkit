# BoundedKit development

Start with [architecture](.codex/architecture.md), [implementation status](.codex/implementation.md),
[feature parity](.codex/parity.md), [testing](.codex/testing.md) and
[releasing](.codex/releasing.md).

- Keep independent Swift 6, strict TypeScript and Go 1.26 implementations.
  Use SwiftPM and Go modules at the root and Bun inside `bun/`. Generate
  lockfiles with their owning tools. Keep production dependencies and
  host frameworks out.
- Define shared behavior in a versioned Markdown contract and add
  [shared YAML cases](spec/README.md) first. Implement TypeScript, then Swift
  and Go. Run all three native suites and parity. Update the matrix,
  implementation status and public docs with observed results and
  intentional differences.
- Model named properties and encapsulated behavior. Keep the domain free
  of application and infrastructure dependencies. Use neutral models in
  tests, fixtures, mocks and package probes. Keep all examples and test
  helpers outside published targets.
- Use two spaces for Swift and TypeScript and `gofmt` for Go. Keep a single
  blank line between methods and functions. Document public APIs with
  TSDoc, DocC or Go doc comments. In TypeScript use ESM, explicit type
  imports, double quotes and no statement-terminating semicolons.
- Preserve user work and copyright notices. Keep generated builds,
  credentials and local caches out of Git. Limit changes to this project.
  Do not push, publish or create external resources without explicit
  authorization.

## Go skills

Use the relevant [project skills](.agents/skills) for Go development.
All nine directories come from [google-go-skills v1.0.0](https://github.com/andireuter/google-go-skills/tree/bc8ffb11187bf7282fcfff487449710bd795316e/skills).
Keep the reference guides, agent metadata and [MIT notice](.agents/LICENSE)
together when updating them. The [consumer skills](skills) are separate.
