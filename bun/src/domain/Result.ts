type Success<T> = {
  readonly isSuccess: true
  readonly isFailure: false
  readonly value: T
  readonly error?: never
}

type Failure<E extends Error> = {
  readonly isSuccess: false
  readonly isFailure: true
  readonly error: E
  readonly value?: never
}

/** An immutable success with a value (or void), or a failure with a typed error. */
export type Result<T = void, E extends Error = Error> = Success<T> | Failure<E>

// A plain { name, message } also satisfies TypeScript's Error constraint.
// Pick preserves optional fields declared on E but exposes missing Error keys.
// Keep the runtime guards for callers that widen the type.
type DeclaredError<E extends Error> = E & Pick<E, keyof Error>

/** Complete an operation without a return value. */
function ok(): Success<void>

/** Return a successful payload. Use fail for an Error. */
function ok<T>(
  value: T extends Error ? Exclude<T, DeclaredError<T>> : T,
): Success<T>
function ok<T>(value?: T): Success<T | undefined> {
  if (value instanceof Error) {
    throw new TypeError("Use Result.fail for an Error")
  }
  return Object.freeze({ isSuccess: true, isFailure: false, value })
}

/** Preserve the original Error instance in a failed outcome. */
function fail<E extends Error>(error: DeclaredError<E>): Failure<E> {
  if (!(error instanceof Error)) {
    throw new TypeError("Result.fail requires an Error")
  }
  return Object.freeze({ isSuccess: false, isFailure: true, error })
}

/** Create outcomes with Result.ok(value), Result.ok() or Result.fail(error). */
export const Result = Object.freeze({ ok, fail })
