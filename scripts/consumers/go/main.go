// Command consumer exercises the public package from a separate Go module.
package main

import (
	"context"
	"fmt"

	bk "github.com/andireuter/boundedkit"
)

type root = bk.Root

type batch struct {
	root
	capacity capacity
}

type capacity struct{ count int }

func (c capacity) Equal(other capacity) bool {
	return c == other
}

type nonnegative struct{}

func (nonnegative) Validate(n int) bk.Result[bk.Unit, bk.UseCaseError] {
	if n < 0 {
		return bk.Fail[bk.Unit](bk.UseCaseError("Negative capacity"))
	}
	return bk.Complete[bk.UseCaseError]()
}

type capacityMapper struct {
	rules bk.Validator[int, bk.UseCaseError]
}

func (m capacityMapper) ToDomain(n int) bk.Result[capacity, bk.UseCaseError] {
	if err, failed := m.rules.Validate(n).Failure(); failed {
		return bk.Fail[capacity](err)
	}
	return bk.OK[bk.UseCaseError](capacity{n})
}

func (capacityMapper) ToRepresentation(value capacity) int {
	return value.count
}

type load struct {
	mapper bk.Mapper[capacity, int, bk.UseCaseError]
}

func (op load) Execute(_ context.Context, n int) bk.Result[capacity, bk.UseCaseError] {
	return op.mapper.ToDomain(n)
}

func main() {
	id, err := bk.IntegerID(7)
	if err != nil {
		panic(err)
	}
	text, err := bk.StringID("7")
	if err != nil {
		panic(err)
	}
	if id == text || id.String() != text.String() {
		panic("lost ID kind")
	}

	var checks bk.ValidationDecorator[int, bk.UseCaseError]
	mapper := capacityMapper{checks.Add(nonnegative{})}
	var operation bk.UseCase[int, capacity, bk.UseCaseError] = load{mapper}
	ctx := context.Background()
	value, ok := operation.Execute(ctx, 8).Value()
	if !ok || mapper.ToRepresentation(value) != 8 {
		panic("failed capacity round trip")
	}

	original := batch{bk.NewRoot(id), capacity{4}}
	updated := batch{original.root, value}
	var aggregate bk.AggregateRoot = updated
	same := bk.SameEntity(original, aggregate)
	unchanged := bk.SameValue(original.capacity, updated.capacity)
	if !same || unchanged {
		panic("incorrect snapshot equality")
	}

	reason, failed := operation.Execute(ctx, -1).Failure()
	if !failed || reason != "Negative capacity" {
		panic("lost rejection")
	}
	fmt.Println(same)
	fmt.Println(unchanged)
	fmt.Println(value.count)
	fmt.Println(reason)
}
