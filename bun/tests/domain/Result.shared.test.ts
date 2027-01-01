import { expect, test } from "bun:test"
import { Result } from "../../src/index"
import { sharedCases } from "../shared"

type Notice = { name: string; message: string }

type Scenario = { id: string } & (
  | { operation: "ok"; value: string | number | boolean | Notice }
  | { operation: "complete" }
  | { operation: "fail"; reason: string }
)

sharedCases<Scenario>("result", (scenario) => {
  switch (scenario.operation) {
    case "ok":
    case "complete": {
      const result =
        scenario.operation === "ok" ? Result.ok(scenario.value) : Result.ok()
      expect(result.isSuccess).toBe(true)
      expect(result.isFailure).toBe(false)
      expect("error" in result).toBe(false)
      expect(result.value).toBe(
        scenario.operation === "ok" ? scenario.value : undefined,
      )
      break
    }
    case "fail": {
      const error = new Error(scenario.reason)
      const result = Result.fail(error)
      expect(result.isSuccess).toBe(false)
      expect(result.isFailure).toBe(true)
      expect("value" in result).toBe(false)
      expect(result.error).toBe(error)
      break
    }
    default:
      throw new Error("Unknown result operation")
  }
})

test("result factories reject invalid JavaScript calls and freeze the outcome", () => {
  expect(() => Reflect.apply(Result.ok, null, [new Error()])).toThrow(TypeError)
  expect(() => Reflect.apply(Result.fail, null, [])).toThrow(TypeError)
  expect(() => Reflect.apply(Result.fail, null, ["error"])).toThrow(TypeError)
  const record = { name: "status", message: "Ready" }
  expect(() => Reflect.apply(Result.fail, null, [record])).toThrow(TypeError)

  for (const result of [Result.ok(2), Result.ok(), Result.fail(new Error())]) {
    expect(Object.isFrozen(result)).toBe(true)
    expect(Reflect.set(result, "isSuccess", !result.isSuccess)).toBe(false)
  }
})
