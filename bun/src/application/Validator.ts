import type { Result } from "../domain/Result.js"
import type { UseCaseError } from "./UseCaseError.js"

/** A synchronous rule that observes a typed input without transforming it. */
export interface Validator<Input, Failure extends Error = UseCaseError> {
  /** Return void success or a typed rejection. */
  readonly validate: (input: Input) => Result<void, Failure>
}
