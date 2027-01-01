import type { Result } from "../domain/Result.js"
import type { UseCaseError } from "./UseCaseError.js"

/** An asynchronous application operation. Choose void for absent input or output. */
export interface UseCase<Input, Output, Failure extends Error = UseCaseError> {
  /** Execute one request and report either a typed output or an expected failure. */
  readonly execute: (input: Input) => Promise<Result<Output, Failure>>
}
