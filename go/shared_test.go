package boundedkit_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"testing"
	"unicode/utf8"

	bk "github.com/andireuter/boundedkit"
)

type scenario struct {
	ID, Operation string
}

func (s scenario) caseID() string {
	return s.ID
}

func decodeCases[T any](data []byte) ([]T, error) {
	// encoding/json silently replaces invalid UTF-8, which can change IDs.
	if !utf8.Valid(data) {
		return nil, errors.New("invalid UTF-8")
	}
	var fixture struct{ Cases []T }
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&fixture); err != nil {
		return nil, err
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return nil, errors.New("trailing data after fixture")
	}
	if len(fixture.Cases) == 0 {
		return nil, errors.New("empty fixture")
	}
	return fixture.Cases, nil
}

func sharedCases[T interface{ caseID() string }](t *testing.T, path string, check func(*testing.T, T)) {
	t.Helper()
	data, err := os.ReadFile("../spec/" + path + ".yaml")
	if err != nil {
		t.Fatal(err)
	}
	cases, err := decodeCases[T](data)
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	report := os.Getenv("BOUNDEDKIT_PARITY") == "1"
	for _, test := range cases {
		t.Run(test.caseID(), func(t *testing.T) {
			if report {
				// Register first so this runs after the case's own cleanups.
				t.Cleanup(func() {
					if !t.Failed() && !t.Skipped() {
						fmt.Println("BOUNDEDKIT_CASE", test.caseID())
					}
				})
			}
			check(t, test)
		})
	}
}

func TestRejectMalformedFixtures(t *testing.T) {
	const valid = `{"cases":[{"id":"one","operation":"check"}]}`
	for name, data := range map[string]string{
		"trailing object": valid + valid,
		"trailing junk":   valid + "!",
		"invalid UTF-8":   "{\"cases\":[{\"id\":\"\xff\",\"operation\":\"check\"}]}",
		"unknown field":   `{"cases":[{"id":"one","operation":"check","skip":true}]}`,
		"no cases":        `{"cases":[]}`,
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := decodeCases[scenario]([]byte(data)); err == nil {
				t.Fatal("accepted malformed fixture")
			}
		})
	}
}

func equal[T comparable](t *testing.T, got, want T) {
	t.Helper()
	if got != want {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func success[T any, E error](t *testing.T, result bk.Result[T, E]) T {
	t.Helper()
	value, ok := result.Value()
	if err, failed := result.Failure(); failed || !ok {
		t.Fatalf("expected success, got failure %v", err)
	}
	return value
}

func failure[T any, E error](t *testing.T, result bk.Result[T, E]) E {
	t.Helper()
	err, failed := result.Failure()
	if value, ok := result.Value(); ok || !failed {
		t.Fatalf("expected failure, got success %#v", value)
	}
	return err
}
