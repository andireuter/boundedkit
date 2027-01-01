// Only the UUID operation is required from the host runtime.
declare const crypto: { randomUUID(): string }

/** An immutable identifier whose kind participates in equality. */
export class EntityId {
  /** The original string or safe integer, including empty strings and zero. */
  readonly value: string | number

  /**
   * Restore an identifier or generate a lowercase UUID v4 when omitted.
   * @throws RangeError for numbers outside the safe integer domain.
   * @throws TypeError for other values or malformed Unicode strings.
   */
  constructor(value: string | number = crypto.randomUUID()) {
    if (typeof value === "number") {
      if (!Number.isSafeInteger(value)) {
        throw new RangeError("EntityId requires a safe integer")
      }
    } else if (typeof value !== "string" || /[\uD800-\uDFFF]/u.test(value)) {
      throw new TypeError("EntityId requires a Unicode string or safe integer")
    }

    this.value = value
    Object.freeze(this)
  }

  /** Compare exact values without converting numbers to strings. */
  equals(other: unknown): boolean {
    return other instanceof EntityId && other.value === this.value
  }

  /** Return display text. Store the original value to preserve its kind. */
  toString(): string {
    return String(this.value)
  }
}
