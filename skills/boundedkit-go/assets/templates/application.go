package main

import (
	"context"
	"fmt"
	"strings"

	bk "github.com/andireuter/boundedkit"
)

type possessionRepository interface {
	findByID(context.Context, bk.EntityID) (possession, bool, error)
	save(context.Context, possession) error
}

type playRequest struct {
	possessionID string
	teamID       string
	quarter      int
	playerID     string
	kind         playType
	points       int
	zone         string
	seconds      int
}

func requireIdentifiers(input playRequest) bk.Result[bk.Unit, bk.UseCaseError] {
	for _, id := range []string{input.possessionID, input.teamID, input.playerID} {
		if strings.TrimSpace(id) == "" {
			return bk.Fail[bk.Unit](bk.UseCaseError("missing identifier"))
		}
	}
	return bk.Complete[bk.UseCaseError]()
}

func requireTeamAndQuarter(input playRequest) bk.Result[bk.Unit, bk.UseCaseError] {
	if !validTeamAndQuarter(input.teamID, input.quarter) {
		return bk.Fail[bk.Unit](bk.UseCaseError("invalid possession"))
	}
	return bk.Complete[bk.UseCaseError]()
}

type registerPlay struct {
	repository possessionRepository
	rules      bk.Validator[playRequest, bk.UseCaseError]
}

func newRegisterPlay(repository possessionRepository) registerPlay {
	var rules bk.ValidationDecorator[playRequest, bk.UseCaseError]
	rules.Add(bk.ValidatorFunc[playRequest, bk.UseCaseError](requireIdentifiers))
	rules.Add(bk.ValidatorFunc[playRequest, bk.UseCaseError](requireTeamAndQuarter))
	return registerPlay{repository: repository, rules: &rules}
}

// Execute validates a play before lookup and saves only an accepted transition.
func (op registerPlay) Execute(ctx context.Context, input playRequest) bk.Result[possession, error] {
	if err := ctx.Err(); err != nil {
		return bk.Fail[possession](err)
	}
	if err, failed := op.rules.Validate(input).Failure(); failed {
		return bk.Fail[possession, error](err)
	}
	id, err := bk.StringID(input.possessionID)
	if err != nil {
		return bk.Fail[possession](err)
	}
	clock, err := newShotClock(input.seconds)
	if err != nil {
		return bk.Fail[possession](err)
	}
	event, err := newPlayEvent(bk.NewEntityID(), input.playerID, input.kind, input.points, input.zone)
	if err != nil {
		return bk.Fail[possession](err)
	}

	current, found, err := op.repository.findByID(ctx, id)
	if err != nil {
		return bk.Fail[possession](fmt.Errorf("load possession: %w", err))
	}
	if found && (current.teamID != input.teamID || current.quarter != input.quarter) {
		return bk.Fail[possession, error](bk.UseCaseError("possession mismatch"))
	}
	if !found {
		current, err = newPossession(id, input.teamID, input.quarter, clock, nil, false)
		if err != nil {
			return bk.Fail[possession](err)
		}
	}
	updated, err := current.registering(event, clock)
	if err != nil {
		return bk.Fail[possession](err)
	}
	if err := op.repository.save(ctx, updated); err != nil {
		return bk.Fail[possession](fmt.Errorf("save possession: %w", err))
	}
	return bk.OK[error](updated)
}
