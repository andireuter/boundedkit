// Command boundedkit-demo registers two plays and restores a closed possession.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"

	bk "github.com/andireuter/boundedkit"
)

func main() {
	if err := demo(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func demo(ctx context.Context) error {
	repository := memoryRepository{
		records: make(map[bk.EntityID]possessionRecord),
		mapper:  possessionMapper{},
	}
	var register bk.UseCase[playRequest, possession, error] = newRegisterPlay(repository)
	request := playRequest{
		possessionID: "possession-7", teamID: "home", quarter: 1,
		playerID: "guard-11", kind: cut, points: 2, zone: "paint", seconds: 14,
	}
	firstResult := register.Execute(ctx, request)
	if err, failed := firstResult.Failure(); failed {
		return err
	}
	first, _ := firstResult.Value()

	request.playerID = "forward-22"
	request.points = 3
	request.zone = "corner-three"
	request.seconds = 6
	nextResult := register.Execute(ctx, request)
	if err, failed := nextResult.Failure(); failed {
		return err
	}
	next, _ := nextResult.Value()
	samePossession := bk.SameEntity(first, next)
	sameClock := bk.SameValue(first.clock, next.clock)
	before, after := first.totalPoints(), next.totalPoints()
	if !samePossession || sameClock || before != 2 || after != 5 {
		return errors.New("unexpected possession, clock or score after registration")
	}
	if len(first.events) != 1 || len(next.events) != 2 || !bk.SameEntity(first.events[0], next.events[0]) {
		return errors.New("registration lost the earlier event")
	}
	fmt.Println("Same possession", samePossession)
	fmt.Println("Same clock", sameClock)
	fmt.Println("Points before and after", before, after)

	closed, err := next.closing()
	if err != nil {
		return err
	}
	if err := repository.save(ctx, closed); err != nil {
		return err
	}
	rejection, failed := register.Execute(ctx, request).Failure()
	if !failed || !errors.Is(rejection, errClosed) {
		return fmt.Errorf("expected a closed possession rejection, got %v", rejection)
	}
	fmt.Println("Registration rejected", rejection)

	restored, found, err := repository.findByID(ctx, closed.ID())
	if err != nil {
		return err
	}
	if !found || !bk.SameEntity(restored, closed) || !restored.closed ||
		restored.teamID != closed.teamID || restored.quarter != closed.quarter ||
		restored.clock != closed.clock || !slices.Equal(restored.events, closed.events) {
		return errors.New("storage changed the possession or its events")
	}
	fmt.Println("Restored events", len(restored.events))
	fmt.Println("Pace over 48 minutes", pacePer48Minutes(25, 12))
	return nil
}
