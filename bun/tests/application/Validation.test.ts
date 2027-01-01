import { expect, test } from "bun:test"
import {
  Result,
  UseCaseError,
  ValidationDecorator,
  type Validator,
} from "../../src/index"
import { sharedCases } from "../shared"

type Check = {
  id: string
  operation: string
  input: number
  minimum: number
  accepted: boolean
  failure?: string
}

sharedCases<Check>(
  "validator",
  (scenario) => {
    expect(scenario.operation).toBe("check")
    const validator: Validator<number> = {
      validate: (input) =>
        input >= scenario.minimum
          ? Result.ok()
          : Result.fail(new UseCaseError("below minimum")),
    }
    const outcome = validator.validate(scenario.input)
    expect(outcome.isSuccess).toBe(scenario.accepted)
    if (outcome.isFailure) expect(outcome.error.message).toBe(scenario.failure!)
    else expect(outcome.value).toBeUndefined()
  },
  "application",
)

type Pipeline = {
  id: string
  operation: string
  input: number
  order: string[]
  reject: string[]
  calls: string[]
  failure?: string
}

sharedCases<Pipeline>(
  "validation-decorator",
  (scenario) => {
    expect(scenario.operation).toBe("validate")
    const decorator = new ValidationDecorator<number>()
    const calls: string[] = []
    const rules = new Map<string, Validator<number>>()
    const failures = new Map(
      scenario.reject.map((name) => [
        name,
        Result.fail(new UseCaseError(name)),
      ]),
    )
    for (const name of scenario.order) {
      const rule = rules.get(name) ?? {
        validate(input: number) {
          expect(input).toBe(scenario.input)
          calls.push(name)
          return failures.get(name) ?? Result.ok()
        },
      }
      rules.set(name, rule)
      expect(decorator.add(rule)).toBe(decorator)
    }

    for (let i = 0; i < 2; i++) {
      calls.length = 0
      const result = decorator.validate(scenario.input)
      expect(calls).toEqual(scenario.calls)
      if (scenario.failure !== undefined)
        expect(result).toBe(failures.get(scenario.failure)!)
      else {
        expect(result.isSuccess).toBe(true)
        expect(result.value).toBeUndefined()
      }
    }
  },
  "application",
)

test("a registration during validation first runs on the next call", () => {
  const decorator = new ValidationDecorator<number>()
  decorator.add({
    validate() {
      decorator.add({ validate: () => Result.fail(new UseCaseError("later")) })
      return Result.ok()
    },
  })
  expect(decorator.validate(1).isSuccess).toBe(true)
  expect(decorator.validate(1).error?.message).toBe("later")
})
