package lab029

import (
	"errors"
	"slices"
	"testing"
)

// TestRun_AtomicRollbackOnInvalidRecord is the regression test for the partial
// import bug: a single invalid record mid-batch used to leave the preceding
// valid records committed to the store, so a retry duplicated them.
func TestRun_AtomicRollbackOnInvalidRecord(t *testing.T) {
	store := &BatchStore{}
	svc := ImportService{Store: store}
	items := []Batch{
		{ID: "b1"},
		{ID: "bad"}, // invalid, placed mid-batch
		{ID: "b3"},
	}

	err := svc.Run(items)
	if !errors.Is(err, ErrInvalid) {
		t.Fatalf("expected ErrInvalid, got %v", err)
	}
	if len(store.Items) != 0 {
		t.Fatalf("store must stay empty on failed import, got %d items: %v", len(store.Items), store.Items)
	}
	ids := []string{}
	for _, b := range store.Items {
		ids = append(ids, b.ID)
	}
	if slices.Contains(ids, "b1") {
		t.Fatalf("valid record b1 leaked into store after atomic failure: %v", store.Items)
	}
}

// TestRun_NoDuplicatesOnRetry ensures that after a failed run, retrying the same
// (still invalid) batch does not accumulate duplicates of the surviving valid
// records — the store must hold zero entries until the whole batch is valid.
func TestRun_NoDuplicatesOnRetry(t *testing.T) {
	store := &BatchStore{}
	svc := ImportService{Store: store}
	items := []Batch{{ID: "b1"}, {ID: "bad"}, {ID: "b3"}}

	_ = svc.Run(items)
	_ = svc.Run(items) // retry

	if len(store.Items) != 0 {
		t.Fatalf("store must remain empty across retries while batch is invalid, got %d: %v", len(store.Items), store.Items)
	}
}

// TestRun_FullBatchCommittedWhenAllValid confirms the happy path still commits
// every record exactly once.
func TestRun_FullBatchCommittedWhenAllValid(t *testing.T) {
	store := &BatchStore{}
	svc := ImportService{Store: store}
	items := []Batch{{ID: "b1"}, {ID: "b2"}, {ID: "b3"}}

	if err := svc.Run(items); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(store.Items) != 3 {
		t.Fatalf("expected 3 committed items, got %d: %v", len(store.Items), store.Items)
	}
	// Empty-id records must be rejected too, not just the "bad" sentinel.
	store2 := &BatchStore{}
	svc2 := ImportService{Store: store2}
	if err := svc2.Run([]Batch{{ID: "ok"}, {ID: ""}}); !errors.Is(err, ErrInvalid) || len(store2.Items) != 0 {
		t.Fatalf("empty id must be invalid and atomic, err=%v items=%v", err, store2.Items)
	}
}

// TestAppend_SingleRecordAtomic guards the single-record path: Append must not
// mutate the slice when validation fails.
func TestAppend_SingleRecordAtomic(t *testing.T) {
	store := &BatchStore{}
	if err := store.Append(Batch{ID: "bad"}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("expected ErrInvalid, got %v", err)
	}
	if len(store.Items) != 0 {
		t.Fatalf("store must stay empty after rejected append, got %v", store.Items)
	}
	if err := store.Append(Batch{ID: "ok"}); err != nil || len(store.Items) != 1 {
		t.Fatalf("valid append must commit, err=%v items=%v", err, store.Items)
	}
}
