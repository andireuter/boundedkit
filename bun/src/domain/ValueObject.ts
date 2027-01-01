/** A domain concept defined by its concrete type and immutable values. */
export abstract class ValueObject {
  /** Compare the concrete type before consulting the domain's value components. */
  equals(other: unknown): boolean {
    return (
      other instanceof ValueObject &&
      Object.getPrototypeOf(this) === Object.getPrototypeOf(other) &&
      this.sameValue(other as this)
    )
  }

  /**
   * Compare all defining fields of two values of the same type.
   * Use nested values' equals methods and compare collections in domain order.
   */
  protected abstract sameValue(other: this): boolean
}
