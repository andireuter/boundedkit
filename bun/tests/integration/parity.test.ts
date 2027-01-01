import { expect, test } from "bun:test"
import { mkdtempSync, rmSync, writeFileSync, mkdirSync } from "node:fs"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { checkCases, inventory } from "../../../scripts/parity"

test("reports must contain each required case exactly once in any order", () => {
  const required = ["a", "b"]
  checkCases("suite", required, ["b", "a"])
  expect(() => checkCases("suite", required, ["a"])).toThrow("missing")
  expect(() => checkCases("suite", required, [])).toThrow("missing")
  expect(() => checkCases("suite", required, ["a", "a", "b"])).toThrow(
    "duplicate",
  )
  expect(() => checkCases("suite", required, ["a", "b", "c"])).toThrow(
    "unexpected",
  )
})

test("fixtures cannot silently lose, duplicate or disable required cases", () => {
  const directory = mkdtempSync(join(tmpdir(), "boundedkit-spec-"))
  try {
    expect(() => inventory(directory)).toThrow("No required cases")
    const folder = join(directory, "domain/v1")
    mkdirSync(join(folder, "tests"), { recursive: true })
    const id = "domain.v1.sample.required"
    writeFileSync(
      join(folder, "sample.md"),
      "## Required cases\n\n| `" + id + "` | Required |\n",
    )
    expect(() => inventory(directory)).toThrow("Missing fixture")
    const fixture = join(folder, "tests/sample.yaml")
    const item = { id, operation: "sample" }
    for (const cases of [[], [item, item], [{ ...item, skip: true }]]) {
      writeFileSync(fixture, JSON.stringify({ cases }))
      expect(() => inventory(directory)).toThrow()
    }
    writeFileSync(fixture, JSON.stringify({ cases: [item] }))
    expect(inventory(directory)).toEqual([id])
  } finally {
    rmSync(directory, { recursive: true, force: true })
  }
})
