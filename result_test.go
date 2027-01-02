package boundedkit_test

import (
	"encoding/json"
	"errors"
	"testing"

	bk "github.com/andireuter/boundedkit"
)

func checkPayload[T comparable](t *testing.T, data json.RawMessage) {
	t.Helper()
	var want T
	if err := json.Unmarshal(data, &want); err != nil {
		t.Fatal(err)
	}
	equal(t, success(t, bk.OK[error](want)), want)
}

func TestResult(t *testing.T) {
	type testCase struct {
		scenario
		Value  json.RawMessage
		Reason string
	}
	sharedCases(t, "domain/v1/tests/result", func(t *testing.T, c testCase) {
		switch c.Operation {
		case "ok":
			if len(c.Value) == 0 {
				t.Fatal("expected a success payload")
			}
			switch c.Value[0] {
			case 'n':
				checkPayload[any](t, c.Value)
			case '{':
				checkPayload[struct{ Name, Message string }](t, c.Value)
			case '"':
				checkPayload[string](t, c.Value)
			case 't', 'f':
				checkPayload[bool](t, c.Value)
			default:
				checkPayload[int](t, c.Value)
			}
		case "complete":
			equal(t, success(t, bk.Complete[error]()), bk.Unit{})
		case "fail":
			err := errors.New(c.Reason)
			equal(t, failure(t, bk.Fail[int](err)), err)
		default:
			t.Fatal("unknown operation", c.Operation)
		}
	})
}

func TestInvalidResultFactories(t *testing.T) {
	var missing *bk.UseCaseError
	var noError error
	var noWrappedError interface {
		error
		Unwrap() error
	}
	for name, run := range map[string]func(){
		"error as payload":               func() { bk.OK[error](errors.New("failure")) },
		"widened error":                  func() { bk.OK[error](any(bk.UseCaseError(""))) },
		"nil error as payload":           func() { bk.OK[error](noError) },
		"nil error interface as payload": func() { bk.OK[error](noWrappedError) },
		"typed nil error as payload":     func() { bk.OK[error](missing) },
		"nil failure":                    func() { bk.Fail[int, error](nil) },
		"typed nil failure":              func() { bk.Fail[int](missing) },
		"widened nil failure":            func() { bk.Fail[int, error](missing) },
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatal("expected a programming error")
				}
			}()
			run()
		})
	}
}

func TestNilDataPayloads(t *testing.T) {
	var data *struct{ Name, Message string }
	equal(t, success(t, bk.OK[error](data)), data)
	equal(t, success(t, bk.OK[error, any](nil)), nil)
}

func TestZeroResultAndZeroError(t *testing.T) {
	var zero bk.Result[int, bk.UseCaseError]
	equal(t, success(t, zero), 0)
	equal(t, failure(t, bk.Fail[int](bk.UseCaseError(""))), bk.UseCaseError(""))
}
