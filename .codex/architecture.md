# Architecture

BoundedKit has independent Swift, TypeScript and Go libraries. They share
[behavioral contracts](../spec/README.md) and fixtures. Each package can
be used on its own. The [API guide](../docs/api.md) describes the public
types and the differences between the languages.

- Domain owns business language, identity, invariants and domain-specific
  ports. Keep it independent of other layers, Bun APIs and frameworks.
- Application orchestrates typed input, validation, calls to the domain and
  output. Depend on narrow ports supplied by the consumer.
- Infrastructure maps domain values to external representations. Leave
  concrete persistence, transport, dependency injection and lifecycle to
  the host.

Prefer explicit immutable properties and behavior over property bags.
Keep invariants behind factories and aggregate methods. Compare entities by
concrete type and ID. Compare value objects by concrete type and complete
value. Avoid empty markers and generic CRUD. Add a shared abstraction only
when a bounded context can demonstrate the contract.

Use the standard Swift.Result with BoundedKit factories and a discriminated
union in TypeScript. Go uses a generic result with private fields and typed
accessors. Keep the payload type mandatory for successful queries. Use void
or Go's Unit for a command without output. Preserve typed errors.

Repository and domain service are context-specific roles. Define the actual
operations locally. Keep tests domain-neutral. AggregateRoot is a distinct
entity subtype so root-only contracts can exclude children at compile time.
In Go, embed Root in the aggregate to satisfy the AggregateRoot interface.
Use cases accept context.Context first. The caller owns goroutine lifetimes.

Use Swift 6 with checked concurrency, native value types and Swift Testing.
Use strict TypeScript with one ESM export and declarations. Keep the Go 1.26
module and [public package](../boundedkit.go) at the root so callers
import `github.com/andireuter/boundedkit`. Put the implementation and
tests in [go/](../go/). Expose types with aliases and forward functions
at the root. Keep the implementation independent of the public package.
Keep all three libraries free of external production dependencies.
Keep examples isolated from tests.
Reusable test doubles belong outside library targets.
