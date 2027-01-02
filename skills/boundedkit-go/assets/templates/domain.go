package main

import (
	"errors"
	"slices"
	"strings"
	"unicode/utf8"

	bk "github.com/andireuter/boundedkit"
)

type shotClock struct{ seconds int }

func newShotClock(seconds int) (shotClock, error) {
	if seconds < 0 || seconds > 24 {
		return shotClock{}, errors.New("invalid shot clock")
	}
	return shotClock{seconds}, nil
}

// Equal compares the remaining time on two clocks.
func (c shotClock) Equal(other shotClock) bool {
	return c == other
}

type courtZone string

func newCourtZone(label string) (courtZone, error) {
	zone := courtZone(strings.ToLower(strings.TrimSpace(label)))
	switch zone {
	case "paint", "midrange", "corner-three", "top-three":
		return zone, nil
	default:
		return "", errors.New("invalid court zone")
	}
}

type playType string

const (
	cut         playType = "cut"
	pickAndRoll playType = "pick-and-roll"
	fastBreak   playType = "fast-break"
	turnover    playType = "turnover"
)

type playEvent struct {
	id       bk.EntityID
	playerID string
	kind     playType
	points   int
	zone     courtZone
}

func validIdentifier(id string) bool {
	return utf8.ValidString(id) && strings.TrimSpace(id) != ""
}

func newPlayEvent(id bk.EntityID, playerID string, kind playType, points int, zone string) (playEvent, error) {
	switch kind {
	case cut, pickAndRoll, fastBreak, turnover:
	default:
		return playEvent{}, errors.New("unknown play type")
	}
	if !validIdentifier(playerID) || points < 0 || points > 3 || (kind == turnover && points != 0) {
		return playEvent{}, errors.New("invalid play event")
	}
	location, err := newCourtZone(zone)
	if err != nil {
		return playEvent{}, err
	}
	return playEvent{id: id, playerID: playerID, kind: kind, points: points, zone: location}, nil
}

// ID identifies the event across snapshots and storage round trips.
func (e playEvent) ID() bk.EntityID {
	return e.id
}

// Embed the private alias so callers can read ID without replacing the root.
type root = bk.Root

type possession struct {
	root
	teamID  string
	quarter int
	clock   shotClock
	events  []playEvent
	closed  bool
}

func validTeamAndQuarter(teamID string, quarter int) bool {
	return validIdentifier(teamID) && quarter >= 1 && quarter <= 4
}

func newPossession(id bk.EntityID, teamID string, quarter int, clock shotClock, events []playEvent, closed bool) (possession, error) {
	if !validTeamAndQuarter(teamID, quarter) || (closed && len(events) == 0) {
		return possession{}, errors.New("invalid possession")
	}
	return possession{
		root: bk.NewRoot(id), teamID: teamID, quarter: quarter,
		clock: clock, events: slices.Clone(events), closed: closed,
	}, nil
}

func (p possession) totalPoints() int {
	total := 0
	for _, event := range p.events {
		total += event.points
	}
	return total
}

var errClosed = errors.New("possession closed")

func (p possession) registering(event playEvent, clock shotClock) (possession, error) {
	if p.closed {
		return possession{}, errClosed
	}
	if clock.seconds == 0 {
		return possession{}, errors.New("clock expired")
	}
	// An append to one snapshot must leave all other snapshots intact.
	p.events = append(slices.Clip(p.events), event)
	p.clock = clock
	return p, nil
}

func (p possession) closing() (possession, error) {
	if len(p.events) == 0 {
		return possession{}, errors.New("empty possession")
	}
	p.events = slices.Clone(p.events)
	p.closed = true
	return p, nil
}

func pacePer48Minutes(possessions int, minutes float64) float64 {
	if possessions >= 0 && minutes > 0 {
		return float64(possessions) / minutes * 48
	}
	return 0
}
