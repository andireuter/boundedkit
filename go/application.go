package boundedkit

import (
	"context"
	"slices"
)

// UseCase executes one request to completion in the caller's goroutine.
// Implementations pass the context through to cancellable dependencies.
// Use [Unit] for absent input or output.
type UseCase[Input, Output any, Failure error] interface {
	Execute(context.Context, Input) Result[Output, Failure]
}

// UseCaseError is an application failure whose string is the original message.
type UseCaseError string

// Error returns the message verbatim.
func (e UseCaseError) Error() string {
	return string(e)
}

// Validator checks input synchronously without transforming it.
type Validator[Input any, Failure error] interface {
	Validate(Input) Result[Unit, Failure]
}

// ValidatorFunc adapts an ordinary function to a [Validator].
type ValidatorFunc[Input any, Failure error] func(Input) Result[Unit, Failure]

// Validate applies the check to input.
func (f ValidatorFunc[Input, Failure]) Validate(input Input) Result[Unit, Failure] {
	return f(input)
}

// ValidationDecorator composes validators in registration order. Its zero
// value accepts all inputs. A copy retains the existing validators but can
// register new rules independently. Keep the decorator and its copies in
// one goroutine. Use a pointer to share subsequent registrations.
type ValidationDecorator[Input any, Failure error] struct {
	rules []Validator[Input, Failure]
}

// Add appends a rule, including repeated registrations, and returns d.
// It panics on a nil validator before changing the registrations.
func (d *ValidationDecorator[Input, Failure]) Add(rule Validator[Input, Failure]) *ValidationDecorator[Input, Failure] {
	if isNil(rule) {
		panic("boundedkit: Add requires a non-nil validator")
	}
	// A non-nil slot past our length belongs to a copy that already
	// appended there. Force append to allocate only when the lists diverge.
	if n := len(d.rules); n < cap(d.rules) && d.rules[:n+1][n] != nil {
		d.rules = slices.Clip(d.rules)
	}
	d.rules = append(d.rules, rule)
	return d
}

// Validate runs the rules registered at entry and returns the first failure unchanged.
func (d *ValidationDecorator[Input, Failure]) Validate(input Input) Result[Unit, Failure] {
	// Range captures the initial slice length. Add only appends, so a rule
	// registered by a callback first participates in the next validation.
	for _, rule := range d.rules {
		result := rule.Validate(input)
		if _, failed := result.Failure(); failed {
			return result
		}
	}
	return Complete[Failure]()
}
