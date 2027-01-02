package boundedkit_test

import (
	"context"
	"slices"
	"testing"

	bk "github.com/andireuter/boundedkit"
)

type double struct{}

func (double) Execute(_ context.Context, input int) bk.Result[int, bk.UseCaseError] {
	if input < 0 {
		return bk.Fail[int](bk.UseCaseError("negative"))
	}
	return bk.OK[bk.UseCaseError](2 * input)
}

type command struct{ calls int }

func (op *command) Execute(_ context.Context, _ bk.Unit) bk.Result[bk.Unit, bk.UseCaseError] {
	op.calls++
	return bk.Complete[bk.UseCaseError]()
}

func TestUseCase(t *testing.T) {
	type testCase struct {
		scenario
		Input, Output int
		Failure       *string
	}
	sharedCases(t, "application/v1/tests/use-case", func(t *testing.T, c testCase) {
		switch c.Operation {
		case "execute":
			var op bk.UseCase[int, int, bk.UseCaseError] = double{}
			result := op.Execute(t.Context(), c.Input)
			if c.Failure != nil {
				equal(t, failure(t, result).Error(), *c.Failure)
			} else {
				equal(t, success(t, result), c.Output)
			}
		case "complete":
			cmd := &command{}
			var op bk.UseCase[bk.Unit, bk.Unit, bk.UseCaseError] = cmd
			success(t, op.Execute(t.Context(), bk.Unit{}))
			equal(t, cmd.calls, 1)
		default:
			t.Fatal("unknown operation", c.Operation)
		}
	})
}

func TestUseCaseError(t *testing.T) {
	type testCase struct {
		scenario
		Message string
	}
	sharedCases(t, "application/v1/tests/use-case-error", func(t *testing.T, c testCase) {
		equal(t, c.Operation, "describe")
		err := bk.UseCaseError(c.Message)
		equal(t, string(err), c.Message)
		equal(t, error(err).Error(), c.Message)
		equal(t, failure(t, bk.Fail[int](err)), err)
	})
}

type minimum int

func (m minimum) Validate(input int) bk.Result[bk.Unit, bk.UseCaseError] {
	if input < int(m) {
		return bk.Fail[bk.Unit](bk.UseCaseError("below minimum"))
	}
	return bk.Complete[bk.UseCaseError]()
}

func TestValidator(t *testing.T) {
	type testCase struct {
		scenario
		Input, Minimum int
		Accepted       bool
		Failure        string
	}
	sharedCases(t, "application/v1/tests/validator", func(t *testing.T, c testCase) {
		equal(t, c.Operation, "check")
		var rule bk.Validator[int, bk.UseCaseError] = minimum(c.Minimum)
		result := rule.Validate(c.Input)
		if c.Accepted {
			success(t, result)
		} else {
			equal(t, failure(t, result).Error(), c.Failure)
		}
	})
}

type rejection struct{ rule string }

func (e *rejection) Error() string {
	return e.rule
}

func TestValidationDecorator(t *testing.T) {
	type testCase struct {
		scenario
		Input                int
		Order, Reject, Calls []string
		Failure              *string
	}
	sharedCases(t, "application/v1/tests/validation-decorator", func(t *testing.T, c testCase) {
		equal(t, c.Operation, "validate")
		var rules bk.ValidationDecorator[int, *rejection]
		var calls []string
		failures := make(map[string]*rejection)
		for _, name := range c.Reject {
			failures[name] = &rejection{name}
		}
		for _, name := range c.Order {
			rule := bk.ValidatorFunc[int, *rejection](func(input int) bk.Result[bk.Unit, *rejection] {
				equal(t, input, c.Input)
				calls = append(calls, name)
				if err := failures[name]; err != nil {
					return bk.Fail[bk.Unit](err)
				}
				return bk.Complete[*rejection]()
			})
			equal(t, rules.Add(rule), &rules)
		}
		var validator bk.Validator[int, *rejection] = &rules
		for range 2 {
			calls = nil
			result := validator.Validate(c.Input)
			if !slices.Equal(calls, c.Calls) {
				t.Fatalf("calls %v, want %v", calls, c.Calls)
			}
			if c.Failure != nil {
				equal(t, failure(t, result), failures[*c.Failure])
			} else {
				success(t, result)
			}
		}
	})
}

func TestRegistrationDuringValidation(t *testing.T) {
	var rules bk.ValidationDecorator[int, bk.UseCaseError]
	rules.Add(bk.ValidatorFunc[int, bk.UseCaseError](func(input int) bk.Result[bk.Unit, bk.UseCaseError] {
		rules.Add(minimum(input + 1))
		return bk.Complete[bk.UseCaseError]()
	}))
	success(t, rules.Validate(3))
	equal(t, failure(t, rules.Validate(3)), bk.UseCaseError("below minimum"))
}

func TestCopiedDecoratorsKeepIndependentRegistrations(t *testing.T) {
	var base bk.ValidationDecorator[int, bk.UseCaseError]
	// Try several lengths so the test also exercises partially filled slices.
	for range 16 {
		base.Add(minimum(1))
		strict, permissive := base, base
		strict.Add(minimum(5))
		permissive.Add(minimum(2))
		success(t, base.Validate(1))
		success(t, permissive.Validate(2))
		equal(t, failure(t, strict.Validate(2)), bk.UseCaseError("below minimum"))
	}
}

func TestInvalidRegistrationLeavesRulesIntact(t *testing.T) {
	type validator = bk.Validator[int, bk.UseCaseError]
	var missing bk.ValidatorFunc[int, bk.UseCaseError]
	for name, rule := range map[string]validator{"nil interface": nil, "nil function": missing} {
		t.Run(name, func(t *testing.T) {
			var rules bk.ValidationDecorator[int, bk.UseCaseError]
			rules.Add(minimum(1))
			defer func() {
				if recover() == nil {
					t.Fatal("expected Add to reject a nil validator")
				}
				success(t, rules.Validate(1))
			}()
			rules.Add(rule)
		})
	}
}
