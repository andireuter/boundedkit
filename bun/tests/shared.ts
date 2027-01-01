import { test } from "bun:test"
import { readFileSync } from "node:fs"

export function sharedCases<T extends { id: string }>(
  feature: string,
  verify: (scenario: T) => void | Promise<void>,
  layer: "application" | "domain" | "infrastructure" = "domain",
) {
  const fixture = new URL(
    `../../spec/${layer}/v1/tests/${feature}.yaml`,
    import.meta.url,
  )
  const { cases }: { cases: T[] } = JSON.parse(readFileSync(fixture, "utf8"))
  if (!cases.length) throw new Error(`Empty ${feature} fixture`)

  for (const scenario of cases) {
    test(scenario.id, async () => {
      await verify(scenario)
      if (process.env.BOUNDEDKIT_PARITY === "1") {
        console.log("BOUNDEDKIT_CASE " + scenario.id)
      }
    })
  }
}
