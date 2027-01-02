package boundedkit

import "reflect"

// Unit is the explicit input or output of an operation carrying no data.
type Unit struct{}

// Result holds a success of type T or the original failure of type E.
// Its zero value is a success with the zero value of T. Reference-valued
// payloads retain their original ownership.
type Result[T any, E error] struct {
	value   T
	failure E
	failed  bool
}

// OK creates a success. It panics for an error payload, including a nil
// interface whose declared type implements error.
func OK[E error, T any](value T) Result[T, E] {
	// A nil interface has no dynamic type for the assertion to inspect.
	_, isError := any(value).(error)
	if isError || (any(value) == nil && reflect.TypeFor[T]().Implements(reflect.TypeFor[error]())) {
		panic("boundedkit: use Fail for errors")
	}
	return Result[T, E]{value: value}
}

// Complete returns success for an operation without a payload.
func Complete[E error]() Result[Unit, E] {
	return Result[Unit, E]{}
}

// Fail preserves err as a typed rejection. It panics for a nil error,
// including an error interface containing a typed nil pointer.
func Fail[T any, E error](err E) Result[T, E] {
	if isNil(err) {
		panic("boundedkit: Fail requires a non-nil error")
	}
	return Result[T, E]{failure: err, failed: true}
}

// Value returns the success payload and whether the operation succeeded.
func (r Result[T, E]) Value() (T, bool) {
	return r.value, !r.failed
}

// Failure returns the original error and whether the operation failed.
func (r Result[T, E]) Failure() (E, bool) {
	return r.failure, r.failed
}
