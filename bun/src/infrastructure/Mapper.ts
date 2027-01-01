import type { Result } from "../domain/Result.js"

/** Synchronous translation between a domain type and one external representation. */
export interface Mapper<Model, Representation, Failure extends Error = Error> {
  /** Restore a validated model or report why the representation is invalid. */
  readonly toDomain: (record: Representation) => Result<Model, Failure>

  /** Project a valid model without performing I/O. */
  readonly toRepresentation: (model: Model) => Representation
}
