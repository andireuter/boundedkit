package main

import (
	"math"
	"slices"
	"testing"

	bk "github.com/andireuter/boundedkit"
)

func TestSnapshotIsolation(t *testing.T) {
	result := (possessionMapper{}).ToDomain(validRecord())
	original, ok := result.Value()
	if !ok {
		err, _ := result.Failure()
		t.Fatal(err)
	}

	// Force spare capacity so two appends would otherwise share the next slot.
	original.events = slices.Grow(original.events, 2)
	branch := func(id string, points int) possession {
		t.Helper()
		key, err := bk.StringID(id)
		if err != nil {
			t.Fatal(err)
		}
		event, err := newPlayEvent(key, "D", cut, points, "paint")
		if err != nil {
			t.Fatal(err)
		}
		p, err := original.registering(event, original.clock)
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	left, right := branch("1", 1), branch("2", 3)
	if original.totalPoints() != 2 || left.totalPoints() != 3 || right.totalPoints() != 5 {
		t.Fatalf("got totals %d, %d, %d, want 2, 3, 5", original.totalPoints(), left.totalPoints(), right.totalPoints())
	}
	closed, err := left.closing()
	if err != nil {
		t.Fatal(err)
	}
	if !closed.closed || left.closed || !bk.SameEntity(left, closed) || !slices.Equal(closed.events, left.events) {
		t.Fatal("closure changed identity, event history or the earlier snapshot")
	}
	closed.events[0].points = 0
	if left.totalPoints() != 3 {
		t.Fatal("closure shares mutable events with the earlier snapshot")
	}
}

func TestPaceInvalidMinutes(t *testing.T) {
	for _, minutes := range []float64{0, -1, math.NaN()} {
		if got := pacePer48Minutes(25, minutes); got != 0 {
			t.Errorf("pace with %v minutes = %v, want 0", minutes, got)
		}
	}
}
