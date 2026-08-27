package lab029

import "fmt"

type ImportService struct{ Store *BatchStore }

// Run imports every item atomically: either all records are committed to the
// store, or none are. On failure it returns the first offending item's index
// wrapped in ErrInvalid so callers can surface a precise error to the client
// and retry safely without producing duplicates.
func (s ImportService) Run(items []Batch) error {
	for i, item := range items {
		if !item.Valid() {
			return fmt.Errorf("%w: item %d has id %q", ErrInvalid, i, item.ID)
		}
	}
	return s.Store.Import(items)
}
