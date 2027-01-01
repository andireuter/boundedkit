import { expect } from "bun:test"
import { Result, type UseCase, UseCaseError } from "../../src/index"
import { sharedCases } from "../shared"

class DoubleValue implements UseCase<number, number> {
  async execute(input: number) {
    await Promise.resolve()
    return input < 0
      ? Result.fail(new UseCaseError("negative"))
      : Result.ok(input * 2)
  }
}

type Request = { id: string } & (
  | { operation: "execute"; input: number; output?: number; failure?: string }
  | { operation: "complete" }
)

sharedCases<Request>(
  "use-case",
  async (scenario) => {
    switch (scenario.operation) {
      case "execute": {
        const operation: UseCase<number, number> = new DoubleValue()
        const outcome = await operation.execute(scenario.input)
        if (outcome.isFailure) {
          expect(outcome.error.message).toBe(scenario.failure!)
        } else {
          expect(outcome.value).toBe(scenario.output!)
        }
        break
      }
      case "complete": {
        let calls = 0
        const command: UseCase<void, void> = {
          async execute() {
            await Promise.resolve()
            calls++
            return Result.ok()
          },
        }
        const outcome = await command.execute()
        expect(outcome.isSuccess).toBe(true)
        expect(outcome.value).toBeUndefined()
        expect(calls).toBe(1)
        break
      }
      default:
        throw new Error("Unknown use case operation")
    }
  },
  "application",
)

sharedCases<{ id: string; operation: string; message: string }>(
  "use-case-error",
  ({ operation, message }) => {
    expect(operation).toBe("describe")
    const error = new UseCaseError(message)
    expect(error).toBeInstanceOf(Error)
    expect(error.message).toBe(message)
    expect(String(error)).toBe(
      message ? "UseCaseError: " + message : "UseCaseError",
    )
    expect(Result.fail(error).error).toBe(error)
  },
  "application",
)
