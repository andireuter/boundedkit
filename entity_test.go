package boundedkit_test

import (
	"encoding/json"
	"errors"
	"regexp"
	"strconv"
	"testing"
	"unicode/utf8"

	bk "github.com/andireuter/boundedkit"
)

// The external key is a JSON string or integer. Never pass it through float64.
type key struct{ value any }

func (k *key) UnmarshalJSON(data []byte) error {
	if data[0] == '"' {
		var text string
		if err := json.Unmarshal(data, &text); err != nil {
			return err
		}
		k.value = text
		return nil
	}
	number, err := strconv.ParseInt(string(data), 10, 64)
	if err != nil {
		return err
	}
	k.value = number
	return nil
}

func (k key) restore() (bk.EntityID, error) {
	switch value := k.value.(type) {
	case string:
		return bk.StringID(value)
	case int64:
		return bk.IntegerID(value)
	default:
		return bk.EntityID{}, errors.New("invalid key")
	}
}

func project(id bk.EntityID) key {
	if n, ok := id.Integer(); ok {
		return key{n}
	}
	return key{id.String()}
}

func (k key) id(t *testing.T) bk.EntityID {
	t.Helper()
	id, err := k.restore()
	if err != nil {
		t.Fatal(err)
	}
	equal(t, project(id), k)
	return id
}

func TestEntityID(t *testing.T) {
	type testCase struct {
		scenario
		Left, Right, Input key
		Equal              bool
		Text               string
	}
	sharedCases(t, "domain/v1/tests/entity-id", func(t *testing.T, c testCase) {
		switch c.Operation {
		case "generate":
			id := bk.NewEntityID()
			if !regexp.MustCompile("^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$").MatchString(id.String()) {
				t.Fatalf("invalid UUID v4 %q", id)
			}
			equal(t, key{id.String()}.id(t), id)
			if id == bk.NewEntityID() {
				t.Fatal("repeated generated ID")
			}
		case "compare":
			left, right := c.Left.id(t), c.Right.id(t)
			equal(t, left == right, c.Equal)
			equal(t, right == left, c.Equal)
			equal(t, left.String(), c.Text)
		case "reject":
			_, err := c.Input.restore()
			if !errors.Is(err, bk.ErrIDOutOfRange) {
				t.Fatalf("expected range error, got %v", err)
			}
		default:
			t.Fatal("unknown operation", c.Operation)
		}
	})
}

func FuzzStringID(f *testing.F) {
	for _, s := range []string{"", "0", "\xff", "e\u0301", "\x00"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		id, err := bk.StringID(s)
		if !utf8.ValidString(s) {
			if !errors.Is(err, bk.ErrInvalidUTF8) {
				t.Fatalf("expected UTF-8 error, got %v", err)
			}
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		equal(t, project(id), key{s})
	})
}

type item struct {
	id   bk.EntityID
	size int
}

func (i item) ID() bk.EntityID {
	return i.id
}

type revision struct{ item }

type entityRecord struct {
	Kind string
	Key  key
	Size int
}

func (record entityRecord) entity(t *testing.T) bk.Entity {
	t.Helper()
	i := item{record.Key.id(t), record.Size}
	switch record.Kind {
	case "item":
		return i
	case "revision":
		return revision{i}
	default:
		t.Fatal("unknown entity", record.Kind)
		return nil
	}
}

func checkIdentity(t *testing.T, left, right bk.Entity, want bool) {
	t.Helper()
	equal(t, bk.SameEntity(left, left), true)
	equal(t, bk.SameEntity(right, right), true)
	equal(t, bk.SameEntity(left, right), want)
	equal(t, bk.SameEntity(right, left), want)
}

func TestEntity(t *testing.T) {
	type testCase struct {
		scenario
		Left, Right entityRecord
		Equal       bool
	}
	sharedCases(t, "domain/v1/tests/entity", func(t *testing.T, c testCase) {
		switch c.Operation {
		case "generate":
			original := item{id: bk.NewEntityID()}
			checkIdentity(t, original, item{id: original.ID(), size: 3}, true)
		case "compare":
			left, right := c.Left.entity(t), c.Right.entity(t)
			equal(t, project(left.ID()), c.Left.Key)
			equal(t, project(right.ID()), c.Right.Key)
			checkIdentity(t, left, right, c.Equal)
		default:
			t.Fatal("unknown operation", c.Operation)
		}
	})
}

func TestMissingAndSpecializedEntities(t *testing.T) {
	original := &item{}
	var missing *item
	for _, other := range []bk.Entity{nil, missing, &revision{*original}} {
		equal(t, bk.SameEntity(original, other), false)
		equal(t, bk.SameEntity(other, original), false)
		equal(t, bk.SameEntity(missing, other), false)
	}
	equal(t, bk.SameEntity(original, &item{size: 5}), true)
}
