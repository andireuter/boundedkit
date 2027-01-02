package boundedkit_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	bk "github.com/andireuter/boundedkit"
)

type itemRecord struct {
	key  key
	size int
}

type batchRecord struct {
	key    key
	limit  int
	closed bool
	items  []itemRecord
}

type batchMapper struct{}

func (batchMapper) ToDomain(record batchRecord) bk.Result[batch, error] {
	if record.limit < 0 {
		return bk.Fail[batch](errors.New("negative limit"))
	}
	id, err := record.key.restore()
	if err != nil {
		return bk.Fail[batch](err)
	}
	items := make([]item, len(record.items))
	for i, child := range record.items {
		childID, err := child.key.restore()
		if err != nil {
			return bk.Fail[batch](err)
		}
		items[i] = item{childID, child.size}
	}
	return bk.OK[error](newBatch(id, record.limit, record.closed, items))
}

func (batchMapper) ToRepresentation(b batch) batchRecord {
	items := make([]itemRecord, len(b.items))
	for i, child := range b.children() {
		items[i] = itemRecord{project(child.ID()), child.size}
	}
	return batchRecord{project(b.ID()), b.capacity.count, b.closed, items}
}

func checkRecord(t *testing.T, got, want batchRecord) {
	t.Helper()
	equal(t, got.key, want.key)
	equal(t, got.limit, want.limit)
	equal(t, got.closed, want.closed)
	if !slices.Equal(got.items, want.items) {
		t.Fatalf("items %#v, want %#v", got.items, want.items)
	}
}

func TestMapper(t *testing.T) {
	type testCase struct {
		scenario
		Key     key
		Limit   int
		Failure string
	}
	sharedCases(t, "infrastructure/v1/tests/mapper", func(t *testing.T, c testCase) {
		var mapper bk.Mapper[batch, batchRecord, error] = batchMapper{}
		original := batchRecord{key: c.Key, limit: c.Limit}
		result := mapper.ToDomain(original)
		switch c.Operation {
		case "round-trip":
			model := success(t, result)
			equal(t, model.ID(), c.Key.id(t))
			equal(t, model.capacity.count, c.Limit)
			checkRecord(t, mapper.ToRepresentation(model), original)
		case "reject":
			equal(t, failure(t, result).Error(), c.Failure)
		default:
			t.Fatal("unknown operation", c.Operation)
		}
	})
}

func TestMapperRejectsInvalidChildID(t *testing.T) {
	record := batchRecord{
		key:   key{"batch"},
		limit: 1,
		items: []itemRecord{{key: key{int64(1 << 53)}}},
	}
	err := failure(t, batchMapper{}.ToDomain(record))
	if !errors.Is(err, bk.ErrIDOutOfRange) {
		t.Fatalf("expected child ID range error, got %v", err)
	}
}

type recordingStore struct {
	reads, writes int
	record        batchRecord
}

func (s *recordingStore) read() batchRecord {
	s.reads++
	return s.record
}

func (s *recordingStore) write(record batchRecord) {
	s.writes++
	s.record = record
}

type appendItem struct {
	store  *recordingStore
	mapper bk.Mapper[batch, batchRecord, error]
}

func (op appendItem) Execute(ctx context.Context, size int) bk.Result[batch, error] {
	var rules bk.ValidationDecorator[int, error]
	rules.Add(bk.ValidatorFunc[int, error](func(n int) bk.Result[bk.Unit, error] {
		if n < 0 {
			return bk.Fail[bk.Unit, error](bk.UseCaseError("negative size"))
		}
		return bk.Complete[error]()
	}))
	if err, failed := rules.Validate(size).Failure(); failed {
		return bk.Fail[batch](err)
	}
	if err := ctx.Err(); err != nil {
		return bk.Fail[batch](err)
	}
	restored := op.mapper.ToDomain(op.store.read())
	original, ok := restored.Value()
	if !ok {
		return restored
	}
	updated, err := original.appending(item{bk.NewEntityID(), size})
	if err != nil {
		return bk.Fail[batch](err)
	}
	op.store.write(op.mapper.ToRepresentation(updated))
	return bk.OK[error](updated)
}

func TestBatchIntegration(t *testing.T) {
	type testCase struct {
		scenario
		Limit, Add, Reads, Writes int
		Closed                    bool
		Sizes, After              []int
		Failure                   *string
	}
	sharedCases(t, "application/v1/tests/batch-integration", func(t *testing.T, c testCase) {
		equal(t, c.Operation, "append")
		original := batchRecord{key: key{""}, limit: c.Limit, closed: c.Closed}
		for i, size := range c.Sizes {
			original.items = append(original.items, itemRecord{key{int64(i)}, size})
		}
		before := original
		before.items = slices.Clone(original.items)
		store := &recordingStore{record: original}
		mapper := batchMapper{}
		var op bk.UseCase[int, batch, error] = appendItem{store, mapper}
		result := op.Execute(t.Context(), c.Add)
		equal(t, store.reads, c.Reads)
		equal(t, store.writes, c.Writes)
		checkRecord(t, original, before)
		equal(t, len(store.record.items), len(c.After))
		for i, size := range c.After {
			equal(t, store.record.items[i].size, size)
		}
		if c.Failure != nil {
			equal(t, failure(t, result).Error(), *c.Failure)
			checkRecord(t, store.record, before)
			return
		}
		updated := success(t, result)
		equal(t, project(updated.ID()), before.key)
		checkRecord(t, store.record, mapper.ToRepresentation(updated))
		saved := store.record
		equal(t, len(saved.items), len(before.items)+1)
		next := saved.items[len(before.items)]
		equal(t, next.size, c.Add)
		if text, ok := next.key.value.(string); !ok || text == "" {
			t.Fatalf("missing generated child ID, got %#v", next.key)
		}
		saved.items = saved.items[:len(before.items)]
		checkRecord(t, saved, before)
	})
}

func TestCanceledAppend(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	store := &recordingStore{}
	op := appendItem{store, batchMapper{}}
	equal(t, failure(t, op.Execute(ctx, 1)), context.Canceled)
	equal(t, store.reads, 0)
	equal(t, store.writes, 0)
}
