package main

import (
	"errors"
	"reflect"
	"testing"

	bk "github.com/andireuter/boundedkit"
)

func validRecord() possessionRecord {
	return possessionRecord{
		id: recordID{text: "7"}, teamID: "A", quarter: 1, seconds: 10,
		events: []eventRecord{
			{id: recordID{number: new(int64)}, playerID: "B", kind: "cut", points: 2, zone: "paint"},
			{id: recordID{text: "0"}, playerID: "C", kind: "turnover", zone: "midrange"},
		},
	}
}

func TestRecordRoundTrip(t *testing.T) {
	record := validRecord()
	record.id = recordID{number: new(int64)}
	mapper := possessionMapper{}
	result := mapper.ToDomain(record)
	p, ok := result.Value()
	if !ok {
		err, _ := result.Failure()
		t.Fatal(err)
	}
	if len(p.events) != 2 || p.ID() != p.events[0].ID() || p.events[0].ID() == p.events[1].ID() {
		t.Fatal("lost numeric zero or confused it with the string key")
	}
	got := mapper.ToRepresentation(p)
	if !reflect.DeepEqual(got, record) {
		t.Fatalf("round trip got %+v, want %+v", got, record)
	}
	got.events[0].points = 0
	*got.id.number = 1
	if p.totalPoints() != 2 || record.events[0].points != 2 || *record.id.number != 0 {
		t.Fatal("mutating the projection changed the model or input record")
	}
}

func TestInvalidRecord(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*possessionRecord)
		want   error
	}{
		{"ambiguous ID", func(r *possessionRecord) { r.id.number = new(int64) }, nil},
		{"invalid ID", func(r *possessionRecord) { r.id.text = "\xff" }, bk.ErrInvalidUTF8},
		{"team", func(r *possessionRecord) { r.teamID = "\xff" }, nil},
		{"clock", func(r *possessionRecord) { r.seconds = -1 }, nil},
		{"empty closed", func(r *possessionRecord) { r.closed, r.events = true, nil }, nil},
		{"player", func(r *possessionRecord) { r.events[1].playerID = "\xff" }, nil},
		{"kind", func(r *possessionRecord) { r.events[1].kind = "unknown" }, nil},
		{"child text ID", func(r *possessionRecord) { r.events[1].id.text = "\xff" }, bk.ErrInvalidUTF8},
		{"child number ID", func(r *possessionRecord) { *r.events[0].id.number = 1 << 53 }, bk.ErrIDOutOfRange},
	} {
		t.Run(tc.name, func(t *testing.T) {
			record := validRecord()
			tc.change(&record)
			err, failed := (possessionMapper{}).ToDomain(record).Failure()
			if !failed {
				t.Fatal("accepted invalid record")
			}
			if tc.want != nil && !errors.Is(err, tc.want) {
				t.Errorf("got %v, want %v", err, tc.want)
			}
		})
	}
}

func TestMismatchedLookupKey(t *testing.T) {
	store := newStore()
	key, err := bk.StringID("7")
	if err != nil {
		t.Fatal(err)
	}
	record := validRecord()
	number := int64(7)
	record.id = recordID{number: &number}
	store.records[key] = record
	if _, failed := newRegisterPlay(store).Execute(t.Context(), validRequest()).Failure(); !failed {
		t.Error("accepted a numeric record under a string key")
	}
	if store.reads != 1 || store.writes != 0 || len(store.records) != 1 {
		t.Errorf("got %d reads, %d writes and %d records, want 1, 0 and 1",
			store.reads, store.writes, len(store.records))
	}
}
