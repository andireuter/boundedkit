import { readFileSync } from "node:fs"
import { join, resolve } from "node:path"
import { spawnSync } from "node:child_process"

const root = resolve(import.meta.dir, "..")

export function checkCases(
  label: string,
  required: string[],
  actual: string[],
) {
  const seen = new Set(actual)
  if (seen.size !== actual.length) {
    throw new Error(label + " reported duplicate cases")
  }

  const missing = required.filter((id) => !seen.has(id))
  const extra = actual.filter((id) => !required.includes(id))
  if (missing.length || extra.length) {
    throw new Error(
      `${label} missing [${missing.join(", ")}] unexpected [${extra.join(", ")}]`,
    )
  }
}

export function inventory(directory: string): string[] {
  const files = [...new Bun.Glob("**/*.{md,yaml,yml}").scanSync(directory)]
  const fixtures = new Set(files.filter((file) => !file.endsWith(".md")))
  const required: string[] = []

  for (const file of files) {
    if (file === "README.md" || !file.endsWith(".md")) continue
    const match =
      /^(domain|application|infrastructure)\/(v[1-9]\d*)\/([a-z0-9-]+)\.md$/.exec(
        file,
      )
    if (!match) throw new Error("Invalid specification path: " + file)
    const [, layer, version, name] = match
    const prefix = [layer, version, name, ""].join(".")
    const fixture = [layer, version, "tests", name + ".yaml"].join("/")
    if (!fixtures.delete(fixture))
      throw new Error("Missing fixture: " + fixture)

    const markdown = readFileSync(join(directory, file), "utf8")
    const table =
      markdown.split(/^## Required cases\s*$/m)[1]?.split(/^## /m)[0] ?? ""
    const ids = [...table.matchAll(/^\|\s*`([^`]+)`\s*\|/gm)].map(
      (row) => row[1]!,
    )
    if (
      !ids.length ||
      new Set(ids).size !== ids.length ||
      ids.some(
        (id) =>
          !id.startsWith(prefix) ||
          !/^[a-z0-9-]+$/.test(id.slice(prefix.length)),
      )
    ) {
      throw new Error("Invalid or empty case inventory: " + file)
    }

    const data = JSON.parse(readFileSync(join(directory, fixture), "utf8"))
    if (!Array.isArray(data.cases))
      throw new Error("Invalid fixture: " + fixture)
    const actual = data.cases.map((item: Record<string, unknown>) => {
      if (
        typeof item.id !== "string" ||
        typeof item.operation !== "string" ||
        !item.operation ||
        "skip" in item ||
        "only" in item ||
        "todo" in item
      ) {
        throw new Error("Invalid or disabled case in " + fixture)
      }
      return item.id
    })
    checkCases(fixture, ids, actual)
    required.push(...ids)
  }

  if (fixtures.size)
    throw new Error("Unmatched fixtures: " + [...fixtures].join(", "))
  if (!required.length) throw new Error("No required cases")
  return required
}

function run(
  command: string,
  cwd: string,
  required: string[],
  args: string[] = [],
) {
  const result = spawnSync(command, ["test", ...args], {
    cwd,
    encoding: "utf8",
    env: { ...process.env, BOUNDEDKIT_PARITY: "1" },
  })
  if (result.error) throw result.error
  process.stdout.write(result.stdout)
  process.stderr.write(result.stderr)
  if (result.status !== 0) throw new Error(command + " test failed")

  const executed = [...result.stdout.matchAll(/^BOUNDEDKIT_CASE (.+)$/gm)].map(
    (row) => row[1]!,
  )
  checkCases(command, required, executed)
}

if (import.meta.main) {
  const required = inventory(join(root, "spec"))
  run("bun", join(root, "bun"), required)
  run("swift", root, required)
  // Go suppresses passing test output without -v and can replay cached reports.
  run("go", root, required, ["-v", "-count=1", "./..."])
  console.log(
    `Parity verified for ${required.length} cases in Bun, Swift and Go.`,
  )
}
