// Package boundedkit provides identities, typed outcomes, validation and
// mapping contracts for domain-driven applications. Concrete models own
// their invariants, repository operations and domain services.
package boundedkit

import (
	"crypto/rand"
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"unicode/utf8"
)

// ErrIDOutOfRange indicates an integer outside the shared safe range.
var ErrIDOutOfRange = errors.New("boundedkit: integer ID outside the safe range")

// ErrInvalidUTF8 indicates a string ID containing malformed UTF-8.
var ErrInvalidUTF8 = errors.New("boundedkit: string ID contains invalid UTF-8")

// EntityID is an immutable, comparable string or integer identity. Its
// zero value is the empty string ID. Use == or use the ID as a map key.
type EntityID struct {
	text    string
	number  int64
	numeric bool
}

// NewEntityID generates a fresh lowercase UUID version 4 string ID.
func NewEntityID() EntityID {
	var b [16]byte
	rand.Read(b[:])
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return EntityID{text: fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:])}
}

// StringID restores the exact UTF-8 spelling of text, or returns [ErrInvalidUTF8].
func StringID(text string) (EntityID, error) {
	if !utf8.ValidString(text) {
		return EntityID{}, ErrInvalidUTF8
	}
	return EntityID{text: text}, nil
}

// IntegerID restores n in the inclusive range ±(2^53 − 1), or returns [ErrIDOutOfRange].
func IntegerID(n int64) (EntityID, error) {
	const max = 1<<53 - 1
	if n < -max || n > max {
		return EntityID{}, ErrIDOutOfRange
	}
	return EntityID{number: n, numeric: true}, nil
}

// Integer reports the stored integer and whether the ID is numeric.
// For a string ID, [EntityID.String] returns the original text.
func (id EntityID) Integer() (int64, bool) {
	return id.number, id.numeric
}

// String renders the ID for display. Check [EntityID.Integer] before
// persisting it so that 7 and "7" remain distinct.
func (id EntityID) String() string {
	if id.numeric {
		return strconv.FormatInt(id.number, 10)
	}
	return id.text
}

// Entity has a stable identity across changes to its state. Create new
// models with [NewEntityID] and retain the original ID on restoration.
type Entity interface {
	ID() EntityID
}

// SameEntity compares the dynamic Go types and IDs of two entities.
// A missing entity, including a typed nil pointer, never compares equal.
// Use one receiver form consistently because T and *T are distinct types.
func SameEntity(a, b Entity) bool {
	return reflect.TypeOf(a) == reflect.TypeOf(b) && !isNil(a) && !isNil(b) && a.ID() == b.ID()
}

// AggregateRoot restricts an operation to entities that embed [Root].
// Define transitions on the concrete model and preserve its root across snapshots.
type AggregateRoot interface {
	Entity
	aggregateRoot()
}

// Root supplies an aggregate's stable ID and distinguishes it from child entities.
// Embed it in the concrete aggregate, using a private alias to hide the field.
type Root struct {
	id EntityID
}

// NewRoot gives an aggregate the supplied identity.
func NewRoot(id EntityID) Root {
	return Root{id: id}
}

// ID returns the aggregate's identity.
func (r Root) ID() EntityID {
	return r.id
}

func (Root) aggregateRoot() {}

// ValueObject defines equality over the significant components of T.
// Comparable structs can use == directly. Compare slices in domain order.
type ValueObject[T any] interface {
	Equal(T) bool
}

// SameValue checks the concrete type before applying the model's equality.
// Missing values never compare equal.
func SameValue[T ValueObject[T]](a T, b any) bool {
	other, ok := b.(T)
	return ok && reflect.TypeOf(a) == reflect.TypeOf(b) && !isNil(a) && !isNil(b) && a.Equal(other)
}

// An interface can hold a nil pointer even when the interface itself is non-nil.
func isNil(v any) bool {
	value := reflect.ValueOf(v)
	switch value.Kind() {
	case reflect.Invalid:
		return true
	case reflect.Chan, reflect.Func, reflect.Map, reflect.Pointer, reflect.Slice:
		return value.IsNil()
	default:
		return false
	}
}
