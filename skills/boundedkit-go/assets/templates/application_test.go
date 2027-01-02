package main

import (
	"context"
	"errors"
	"slices"
	"testing"

	bk "github.com/andireuter/boundedkit"
)

func validRequest() playRequest {
	return playRequest{
		possessionID: "7", teamID: "A", quarter: 1,
		playerID: "B", kind: cut, points: 2, zone: "paint", seconds: 10,
	}
}

// Count attempts, including writes that would leave the stored value unchanged.
type recordingStore struct {
	memoryRepository
	reads, writes     int
	readCtx, writeCtx context.Context
	readErr, writeErr error
}

func newStore() *recordingStore {
	return &recordingStore{memoryRepository: memoryRepository{
		records: make(map[bk.EntityID]possessionRecord),
		mapper:  possessionMapper{},
	}}
}

func (s *recordingStore) findByID(ctx context.Context, id bk.EntityID) (possession, bool, error) {
	s.reads++
	s.readCtx = ctx
	if s.readErr != nil {
		return possession{}, false, s.readErr
	}
	return s.memoryRepository.findByID(ctx, id)
}

func (s *recordingStore) save(ctx context.Context, p possession) error {
	s.writes++
	s.writeCtx = ctx
	if s.writeErr != nil {
		return s.writeErr
	}
	return s.memoryRepository.save(ctx, p)
}

func TestRegisterAndRestore(t *testing.T) {
	store := newStore()
	op := newRegisterPlay(store)
	request := validRequest()
	register := func() possession {
		t.Helper()
		result := op.Execute(t.Context(), request)
		if err, failed := result.Failure(); failed {
			t.Fatal(err)
		}
		p, _ := result.Value()
		return p
	}
	first := register()
	request.points, request.seconds = 3, 5
	next := register()
	if store.reads != 2 || store.writes != 2 || len(store.records) != 1 {
		t.Fatalf("got %d reads, %d writes and %d records, want 2, 2 and 1",
			store.reads, store.writes, len(store.records))
	}
	if !bk.SameEntity(first, next) || first.totalPoints() != 2 || next.totalPoints() != 5 ||
		len(first.events) != 1 || len(next.events) != 2 || first.events[0] != next.events[0] {
		t.Fatal("registration changed the earlier snapshot or lost the original event")
	}
	restored, found, err := store.findByID(t.Context(), next.ID())
	if err != nil {
		t.Fatal(err)
	}
	if !found || !bk.SameEntity(restored, next) || restored.clock != next.clock || !slices.Equal(restored.events, next.events) {
		t.Fatal("latest snapshot did not survive the round trip")
	}
}

func TestValidationBeforeLookup(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*playRequest)
		want   error
	}{
		{"first failure", func(r *playRequest) { r.teamID, r.quarter = " ", 5 }, bk.UseCaseError("missing identifier")},
		{"invalid ID", func(r *playRequest) { r.possessionID = "\xff" }, bk.ErrInvalidUTF8},
		{"invalid team", func(r *playRequest) { r.teamID = "\xff" }, nil},
		{"invalid player", func(r *playRequest) { r.playerID = "\xff" }, nil},
		{"quarter", func(r *playRequest) { r.quarter = 5 }, nil},
		{"clock", func(r *playRequest) { r.seconds = 25 }, nil},
		{"points", func(r *playRequest) { r.points = -1 }, nil},
		{"turnover with points", func(r *playRequest) { r.kind = turnover }, nil},
		{"zone", func(r *playRequest) { r.zone = "unknown" }, nil},
		{"type", func(r *playRequest) { r.kind = "unknown" }, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := newStore()
			request := validRequest()
			tc.change(&request)
			err, failed := newRegisterPlay(store).Execute(t.Context(), request).Failure()
			if !failed {
				t.Error("accepted invalid request")
			}
			if tc.want != nil && !errors.Is(err, tc.want) {
				t.Errorf("got %v, want %v", err, tc.want)
			}
			if store.reads != 0 || store.writes != 0 {
				t.Errorf("got %d reads and %d writes, want neither", store.reads, store.writes)
			}
		})
	}
}

func TestCanceledRequest(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	store := newStore()
	err, failed := newRegisterPlay(store).Execute(ctx, validRequest()).Failure()
	if !failed || !errors.Is(err, context.Canceled) {
		t.Errorf("got %v, want cancellation", err)
	}
	if store.reads != 0 || store.writes != 0 {
		t.Errorf("canceled request made %d reads and %d writes", store.reads, store.writes)
	}
}

func TestRepositoryErrors(t *testing.T) {
	unavailable := errors.New("unavailable")
	for _, tc := range []struct {
		name              string
		readErr, writeErr error
		writes            int
	}{
		{"read", unavailable, nil, 0},
		{"write", nil, unavailable, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := newStore()
			store.readErr, store.writeErr = tc.readErr, tc.writeErr
			ctx := t.Context()
			err, failed := newRegisterPlay(store).Execute(ctx, validRequest()).Failure()
			if !failed || !errors.Is(err, unavailable) {
				t.Errorf("got %v, want wrapped repository error", err)
			}
			if store.reads != 1 || store.writes != tc.writes || len(store.records) != 0 {
				t.Errorf("got %d reads, %d writes and %d records, want 1, %d and 0",
					store.reads, store.writes, len(store.records), tc.writes)
			}
			if store.readCtx != ctx || tc.writes > 0 && store.writeCtx != ctx {
				t.Error("repository did not receive caller context")
			}
		})
	}
}

func TestClosedBeforeExpired(t *testing.T) {
	store := newStore()
	record := validRecord()
	record.closed = true
	id, err := record.id.restore()
	if err != nil {
		t.Fatal(err)
	}
	store.records[id] = record
	request := validRequest()
	request.seconds = 0
	rejection, failed := newRegisterPlay(store).Execute(t.Context(), request).Failure()
	if !failed || !errors.Is(rejection, errClosed) {
		t.Errorf("got %v, want closed possession", rejection)
	}
	if store.reads != 1 || store.writes != 0 {
		t.Errorf("got %d reads and %d writes, want 1 and 0", store.reads, store.writes)
	}
}
