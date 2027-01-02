---
name: boundedkit-go
description: Integrate github.com/andireuter/boundedkit into a Go project, implement or test its domain models, validators, use cases and mappers, or adapt the runnable Go example.
---

# BoundedKit for Go

Use the shared `boundedkit` skill for modeling decisions when available.
Run `go version` and `go env GOMOD GOWORK` in the consumer. Preserve its
dependency versions and workspace. Import `bk "github.com/andireuter/boundedkit"`
with Go 1.26 or later. To add the first tagged release to a module, run
`go get github.com/andireuter/boundedkit@v1.1.0`. Use the requested Go
version tag when the consumer targets a later release.

For a new project beside a local `boundedkit` checkout, run these commands
in the empty project directory. Substitute its module path for the example.

```sh
go mod init example.com/consumer
go mod edit -replace=github.com/andireuter/boundedkit=../boundedkit
go mod edit -require=github.com/andireuter/boundedkit@v0.0.0
```

Use `v0.0.0` only with the local replacement. After adding imports, check
`go mod tidy -diff`.

## Model an operation

- Implement `ID() bk.EntityID` on entities. Embed a private alias of `bk.Root`
  initialized with `bk.NewRoot(id)` on aggregate roots. Keep a consistent
  pointer or value form because `bk.SameEntity` checks concrete type and ID.
- Use `bk.NewEntityID()` for fresh identities. Restore keys with `bk.StringID`
  or `bk.IntegerID` and handle errors. Check `id.Integer()` before storing
  `id.String()` so numeric keys stay numeric, including on children.
- Use `==` for comparable structs when field equality matches domain equality.
  Otherwise implement `Equal(T) bool` and call `bk.SameValue`. Clone mutable
  collections when creating snapshots. `slices.Clip` prevents an append from
  reusing spare capacity but still shares existing elements. `slices.Clone`
  copies the elements shallowly.
- Implement `Execute(context.Context, Input) bk.Result[Output, Failure]`.
  Pass the caller's context to repository methods and respect cancellation.
  Use `bk.Unit{}` for absent input, `bk.OK[Failure](value)` for data and
  `bk.Complete[Failure]()` for a command without output.
- Use `bk.Fail[Output](err)` when the error's static type matches `Failure`.
  To return a concrete `bk.UseCaseError` as `bk.Result[Output, error]`, use
  `bk.Fail[Output, error](err)`. A nil failure (including a typed nil pointer)
  or an error payload passed to `OK` panics. Check the boolean from
  `Failure()` or `Value()`. A zero result is a success.
- Register synchronous rules with `bk.ValidationDecorator[Input, Failure]`.
  Add non-nil rules in order, using `bk.ValidatorFunc` to adapt functions.
  Keep the decorator in one goroutine and return the first rejection.
  Validate input before lookup, then let the aggregate enforce state-dependent
  rules. Save only accepted transitions. Wrap storage errors with `%w`
  to preserve their identity.
- Implement `bk.Mapper[Model, Record, Failure]`. Validate stored values in
  `ToDomain` and project records in `ToRepresentation`. Keep I/O in an adapter.
  Verify that a restored root matches the lookup key, including its kind.

Run `go test ./...` and `go vet ./...` in the consumer module. Cover snapshot
isolation, record round trips, cancellation, invalid input without reads
and rejections without writes. Use `go test -race ./...` for shared state.

## Optional example

From this skill directory, copy the example to a new directory beside
the `boundedkit` checkout. The helper refuses existing paths and requires a
local checkout with the Go module. The demo has its own `go.mod` and
includes the regression tests for validation, snapshots and storage.

```sh
scripts/copy_templates.sh /path/to/go-example
GOWORK=off go vet -C /path/to/go-example ./...
GOWORK=off go test -C /path/to/go-example -race ./...
GOWORK=off go run -C /path/to/go-example .
```

The copy uses `../boundedkit` when the checkout is a sibling. If the
skill is linked from a checkout and the destination is elsewhere, the helper
uses that checkout's absolute path. Adjust the copied `go.mod` if you move it.

Start at [main.go](assets/templates/main.go). Follow a play through
[validation and lookup](assets/templates/application.go), the
[aggregate transition](assets/templates/domain.go) and
[record mapping](assets/templates/infrastructure.go). Adapt the patterns
to the consumer's own vocabulary.
