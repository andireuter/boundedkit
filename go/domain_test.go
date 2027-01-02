package boundedkit_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	bk "github.com/andireuter/boundedkit"
)

type capacity struct{ count int }
type offset struct{ count int }
type label struct{ text string }
type settings struct {
	capacity capacity
	name     label
}

func (c capacity) Equal(other capacity) bool {
	return c == other
}

func (o offset) Equal(other offset) bool {
	return o == other
}

func (l label) Equal(other label) bool {
	return l == other
}

func (s settings) Equal(other settings) bool {
	return s.capacity.Equal(other.capacity) && s.name.Equal(other.name)
}

type valueRecord struct {
	Kind  string
	Count int
	Label string
}

func (v valueRecord) build(t *testing.T) any {
	t.Helper()
	switch v.Kind {
	case "capacity":
		return capacity{v.Count}
	case "offset":
		return offset{v.Count}
	case "label":
		return label{v.Label}
	case "settings":
		return settings{capacity{v.Count}, label{v.Label}}
	default:
		t.Fatal("unknown value", v.Kind)
		return nil
	}
}

func compareValues(a, b any) bool {
	switch v := a.(type) {
	case capacity:
		return bk.SameValue(v, b)
	case offset:
		return bk.SameValue(v, b)
	case label:
		return bk.SameValue(v, b)
	case settings:
		return bk.SameValue(v, b)
	default:
		return false
	}
}

func TestValueObject(t *testing.T) {
	type testCase struct {
		scenario
		Left, Right valueRecord
		Equal       bool
	}
	sharedCases(t, "domain/v1/tests/value-object", func(t *testing.T, c testCase) {
		equal(t, c.Operation, "compare")
		left, right := c.Left.build(t), c.Right.build(t)
		equal(t, compareValues(left, left), true)
		equal(t, compareValues(right, right), true)
		equal(t, compareValues(left, right), c.Equal)
		equal(t, compareValues(right, left), c.Equal)
		equal(t, compareValues(left, nil), false)
	})
}

type sequence struct {
	values    []int
	cachedSum int
}

func (s sequence) Equal(other sequence) bool {
	return slices.Equal(s.values, other.values)
}

func TestOrderedValueComponents(t *testing.T) {
	a := sequence{values: []int{1, 2}}
	equal(t, bk.SameValue(a, sequence{values: []int{1, 2}, cachedSum: 3}), true)
	equal(t, bk.SameValue(a, sequence{values: []int{2, 1}}), false)
	equal(t, bk.SameValue(a, sequence{values: []int{1}}), false)
}

type root = bk.Root

type batch struct {
	root
	capacity capacity
	closed   bool
	items    []item
}

func newBatch(id bk.EntityID, count int, closed bool, items []item) batch {
	return batch{bk.NewRoot(id), capacity{count}, closed, slices.Clone(items)}
}

func (b batch) children() []item {
	return slices.Clone(b.items)
}

func (b batch) appending(next item) (batch, error) {
	if b.closed {
		return batch{}, errors.New("closed")
	}
	if len(b.items) >= b.capacity.count {
		return batch{}, errors.New("full")
	}
	b.items = append(slices.Clip(b.items), next)
	return b, nil
}

func sizes(items []item) []int {
	result := make([]int, len(items))
	for i, v := range items {
		result[i] = v.size
	}
	return result
}

func TestAggregateRoot(t *testing.T) {
	type testCase struct {
		scenario
		Left, Right, Key  key
		Kind, Outcome     string
		Equal, Closed     bool
		Count, Add        int
		Sizes, SizesAfter []int
	}
	sharedCases(t, "domain/v1/tests/aggregate-root", func(t *testing.T, c testCase) {
		switch c.Operation {
		case "compare":
			var left bk.AggregateRoot = newBatch(c.Left.id(t), 0, false, nil)
			var right bk.Entity
			switch c.Kind {
			case "batch":
				right = newBatch(c.Right.id(t), 9, true, nil)
			case "item":
				right = item{id: c.Right.id(t)}
				if _, ok := right.(bk.AggregateRoot); ok {
					t.Fatal("child accepted as root")
				}
			default:
				t.Fatal("unknown kind", c.Kind)
			}
			checkIdentity(t, left, right, c.Equal)
		case "append":
			items := make([]item, len(c.Sizes))
			for i, size := range c.Sizes {
				items[i] = item{key{int64(i)}.id(t), size}
			}
			original := newBatch(c.Key.id(t), c.Count, c.Closed, items)
			if len(items) > 0 {
				items[0].size++
				original.children()[0].size++
			}
			next := item{bk.NewEntityID(), c.Add}
			updated, err := original.appending(next)
			after := original
			if err != nil {
				equal(t, err.Error(), c.Outcome)
			} else {
				equal(t, c.Outcome, "accepted")
				checkIdentity(t, original, updated, true)
				equal(t, updated.capacity, original.capacity)
				equal(t, updated.closed, original.closed)
				if !slices.Equal(updated.children(), append(original.children(), next)) {
					t.Fatal("changed child identity or order")
				}
				after = updated
			}
			if got := sizes(original.children()); !slices.Equal(got, c.Sizes) {
				t.Fatalf("original changed to %v", got)
			}
			if got := sizes(after.children()); !slices.Equal(got, c.SizesAfter) {
				t.Fatalf("got %v, want %v", got, c.SizesAfter)
			}
		default:
			t.Fatal("unknown operation", c.Operation)
		}
	})
}

type batchRepository interface {
	save(context.Context, batch)
	lookup(context.Context, bk.EntityID) (batch, bool)
}

type memoryBatches map[bk.EntityID]batch

func (m memoryBatches) save(_ context.Context, b batch) {
	m[b.ID()] = b
}

func (m memoryBatches) lookup(_ context.Context, id bk.EntityID) (batch, bool) {
	b, ok := m[id]
	return b, ok
}

func TestRepository(t *testing.T) {
	type testCase struct {
		scenario
		Writes []struct {
			Key   key
			Count int
		}
		Query         key
		ExpectedCount *int
	}
	sharedCases(t, "domain/v1/tests/repository", func(t *testing.T, c testCase) {
		equal(t, c.Operation, "lookup")
		var repo batchRepository = memoryBatches{}
		for _, write := range c.Writes {
			repo.save(t.Context(), newBatch(write.Key.id(t), write.Count, false, nil))
		}
		id := c.Query.id(t)
		got, found := repo.lookup(t.Context(), id)
		equal(t, found, c.ExpectedCount != nil)
		if found {
			equal(t, got.ID(), id)
			equal(t, got.capacity.count, *c.ExpectedCount)
		}
	})
}

func throughput(items, minutes int) float64 {
	if items < 0 || minutes <= 0 {
		return 0
	}
	return float64(items) / float64(minutes)
}

func TestDomainService(t *testing.T) {
	type testCase struct {
		scenario
		Items, Minutes int
		Rate           float64
	}
	sharedCases(t, "domain/v1/tests/domain-service", func(t *testing.T, c testCase) {
		equal(t, c.Operation, "estimate")
		for range 2 {
			equal(t, throughput(c.Items, c.Minutes), c.Rate)
		}
	})
}
