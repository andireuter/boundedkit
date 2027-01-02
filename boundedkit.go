// Package boundedkit provides identities, typed outcomes, validation and
// mapping contracts for domain-driven applications. Concrete models own
// their invariants, repository operations and domain services.
package boundedkit

import impl "github.com/andireuter/boundedkit/go"

// ErrIDOutOfRange indicates an integer outside the shared safe range.
var ErrIDOutOfRange = impl.ErrIDOutOfRange

// ErrInvalidUTF8 indicates a string ID containing malformed UTF-8.
var ErrInvalidUTF8 = impl.ErrInvalidUTF8

// EntityID is an immutable, comparable string or integer identity. Its
// zero value is the empty string ID. Use Integer to distinguish 7 from "7".
type EntityID = impl.EntityID

// NewEntityID generates a fresh lowercase UUID version 4 string ID.
func NewEntityID() EntityID {
	return impl.NewEntityID()
}

// StringID restores the exact UTF-8 spelling of text, or returns [ErrInvalidUTF8].
func StringID(text string) (EntityID, error) {
	return impl.StringID(text)
}

// IntegerID restores n in the inclusive range ±(2^53 − 1), or returns [ErrIDOutOfRange].
func IntegerID(n int64) (EntityID, error) {
	return impl.IntegerID(n)
}

// Entity has a stable identity across changes to its state. Its ID method
// returns the original [EntityID] on restoration.
type Entity = impl.Entity

// SameEntity compares the dynamic Go types and IDs of two entities.
// A missing entity, including a typed nil pointer, never compares equal.
// Use one receiver form consistently because T and *T are distinct types.
func SameEntity(a, b Entity) bool {
	return impl.SameEntity(a, b)
}

// AggregateRoot restricts an operation to entities that embed [Root].
type AggregateRoot = impl.AggregateRoot

// Root supplies an aggregate's stable ID and distinguishes it from child entities.
// Embed it in the concrete aggregate, using a private alias to hide the field.
type Root = impl.Root

// NewRoot gives an aggregate the supplied identity.
func NewRoot(id EntityID) Root {
	return impl.NewRoot(id)
}

// ValueObject defines equality over the significant components of T via Equal.
type ValueObject[T any] = impl.ValueObject[T]

// SameValue checks the concrete type before applying the model's equality.
// Missing values never compare equal.
func SameValue[T ValueObject[T]](a T, b any) bool {
	return impl.SameValue(a, b)
}

// Unit is the explicit input or output of an operation carrying no data.
type Unit = impl.Unit

// Result holds a success of type T or the original failure of type E.
// Its zero value is a success with the zero value of T. Use Value and
// Failure to inspect the outcome.
type Result[T any, E error] = impl.Result[T, E]

// OK creates a success. It panics for an error payload, including a nil
// interface whose declared type implements error.
func OK[E error, T any](value T) Result[T, E] {
	return impl.OK[E](value)
}

// Complete returns success for an operation without a payload.
func Complete[E error]() Result[Unit, E] {
	return impl.Complete[E]()
}

// Fail preserves err as a typed rejection. It panics for a nil error,
// including an error interface containing a typed nil pointer.
func Fail[T any, E error](err E) Result[T, E] {
	return impl.Fail[T](err)
}

// UseCase executes one request to completion in the caller's goroutine.
// Implementations pass the context through to cancellable dependencies.
// Use [Unit] for absent input or output.
type UseCase[Input, Output any, Failure error] = impl.UseCase[Input, Output, Failure]

// UseCaseError is an application failure whose string is the original message.
type UseCaseError = impl.UseCaseError

// Validator checks input synchronously without transforming it.
type Validator[Input any, Failure error] = impl.Validator[Input, Failure]

// ValidatorFunc adapts an ordinary function to a [Validator].
type ValidatorFunc[Input any, Failure error] = impl.ValidatorFunc[Input, Failure]

// ValidationDecorator composes validators in registration order. Its zero
// value accepts all inputs. A copy retains the existing validators but can
// register new rules independently. Keep the decorator and its copies in
// one goroutine. Use a pointer to share subsequent registrations.
type ValidationDecorator[Input any, Failure error] = impl.ValidationDecorator[Input, Failure]

// Mapper translates between a domain model and its external representation
// without I/O. ToDomain validates and restores a model. ToRepresentation
// projects a valid model, preserving identity and all meaningful data.
type Mapper[Model, Representation any, Failure error] = impl.Mapper[Model, Representation, Failure]
