# Architecture

BoundedKit has independent Swift and TypeScript libraries. They share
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
union in TypeScript. Keep the payload type mandatory for successful queries.
Use void for a successful command without output. Preserve typed errors.

Repository and domain service are context-specific roles. Define the actual
operations locally. Keep tests domain-neutral. AggregateRoot is a distinct
entity subtype so root-only contracts can exclude children at compile time.

Use Swift 6 with checked concurrency, native value types and Swift Testing.
Use strict TypeScript with one ESM export and declarations. Keep both
production dependency graphs empty. Keep examples isolated from tests.
Reusable test doubles belong outside library targets.
