package lab029

import "testing"

func TestBug029BatchAppendIsAtomic(t *testing.T) {
	store := &BatchStore{}
	err := (ImportService{Store: store}).Run([]Batch{{ID: "a"}, {ID: "bad"}, {ID: "c"}})
	if err == nil {
		t.Fatal("invalid import accepted")
	}
	if len(store.Items) != 0 {
		t.Fatalf("partial import %#v", store.Items)
	}
}

func TestBug029BatchAppendIsAtomicRegression(t *testing.T) {
	store := &BatchStore{}
	if err := (ImportService{Store: store}).Run([]Batch{{ID: "a"}, {ID: "c"}}); err != nil || len(store.Items) != 2 {
		t.Fatal(err)
	}
}
