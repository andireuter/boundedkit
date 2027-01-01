/** A message-bearing application failure. More specific error types may also be used. */
export class UseCaseError extends Error {
  /** The original developer-readable message. */
  declare readonly message: string

  /** Preserve the supplied text, including an empty message. */
  constructor(message: string) {
    super(message)
    this.name = "UseCaseError"
    Object.defineProperty(this, "message", {
      writable: false,
      configurable: false,
    })
  }
}
