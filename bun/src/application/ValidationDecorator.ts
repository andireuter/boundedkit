import { Result } from "../domain/Result.js"
import type { UseCaseError } from "./UseCaseError.js"
import type { Validator } from "./Validator.js"

/**
 * A reusable sequence of validators with fixed input and failure types.
 * Both are invariant because any reference can register new rules.
 */
export class ValidationDecorator<
  in out Input,
  in out Failure extends Error = UseCaseError,
> implements Validator<Input, Failure> {
  readonly #validators: Validator<Input, Failure>[] = []

  /** Append one registration and return this decorator for chaining. */
  add(validator: Validator<Input, Failure>): this {
    this.#validators.push(validator)
    return this
  }

  /** Run the current registrations in order and return the first failure unchanged. */
  validate(input: Input): Result<void, Failure> {
    for (const validator of this.#validators.slice()) {
      const result = validator.validate(input)
      if (result.isFailure) return result
    }
    return Result.ok()
  }
}
