package main

import (
	"context"
	"errors"
	"fmt"

	bk "github.com/andireuter/boundedkit"
)

// A present number distinguishes integer zero from an empty string key.
type recordID struct {
	text   string
	number *int64
}

func storeID(id bk.EntityID) recordID {
	if n, ok := id.Integer(); ok {
		return recordID{number: &n}
	}
	return recordID{text: id.String()}
}

func (id recordID) restore() (bk.EntityID, error) {
	if id.number == nil {
		return bk.StringID(id.text)
	}
	if id.text != "" {
		return bk.EntityID{}, errors.New("ambiguous identifier")
	}
	return bk.IntegerID(*id.number)
}

type eventRecord struct {
	id       recordID
	playerID string
	kind     string
	points   int
	zone     string
}

type possessionRecord struct {
	id      recordID
	teamID  string
	quarter int
	seconds int
	closed  bool
	events  []eventRecord
}

type possessionMapper struct{}

// ToRepresentation copies the events and preserves each ID's original kind.
func (possessionMapper) ToRepresentation(p possession) possessionRecord {
	events := make([]eventRecord, len(p.events))
	for i, e := range p.events {
		events[i] = eventRecord{
			id: storeID(e.ID()), playerID: e.playerID, kind: string(e.kind),
			points: e.points, zone: string(e.zone),
		}
	}
	return possessionRecord{
		id: storeID(p.ID()), teamID: p.teamID, quarter: p.quarter,
		seconds: p.clock.seconds, closed: p.closed, events: events,
	}
}

// ToDomain restores the possession only when the entire record is valid.
func (possessionMapper) ToDomain(record possessionRecord) bk.Result[possession, error] {
	id, err := record.id.restore()
	if err != nil {
		return bk.Fail[possession](fmt.Errorf("restore possession ID: %w", err))
	}
	clock, err := newShotClock(record.seconds)
	if err != nil {
		return bk.Fail[possession](err)
	}
	events := make([]playEvent, len(record.events))
	for i, entry := range record.events {
		childID, err := entry.id.restore()
		if err != nil {
			return bk.Fail[possession](fmt.Errorf("restore event %d ID: %w", i, err))
		}
		events[i], err = newPlayEvent(childID, entry.playerID, playType(entry.kind), entry.points, entry.zone)
		if err != nil {
			return bk.Fail[possession](fmt.Errorf("restore event %d: %w", i, err))
		}
	}
	restored, err := newPossession(id, record.teamID, record.quarter, clock, events, record.closed)
	if err != nil {
		return bk.Fail[possession](err)
	}
	return bk.OK[error](restored)
}

// This single-goroutine demo stores records, so every lookup exercises restoration.
type memoryRepository struct {
	records map[bk.EntityID]possessionRecord
	mapper  bk.Mapper[possession, possessionRecord, error]
}

func (r memoryRepository) findByID(ctx context.Context, id bk.EntityID) (possession, bool, error) {
	if err := ctx.Err(); err != nil {
		return possession{}, false, err
	}
	record, found := r.records[id]
	if !found {
		return possession{}, false, nil
	}
	result := r.mapper.ToDomain(record)
	if err, failed := result.Failure(); failed {
		return possession{}, false, err
	}
	p, _ := result.Value()
	if p.ID() != id {
		return possession{}, false, errors.New("stored possession ID differs from lookup key")
	}
	return p, true, nil
}

func (r memoryRepository) save(ctx context.Context, p possession) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.records[p.ID()] = r.mapper.ToRepresentation(p)
	return nil
}
