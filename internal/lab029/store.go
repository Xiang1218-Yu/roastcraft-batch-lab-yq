package lab029

// BatchStore holds imported batches. Append validates a single record but does
// not mutate the store on failure, so it is safe to retry. The bulk import path
// should prefer Import to guarantee atomicity across the whole request.
type BatchStore struct{ Items []Batch }

// Append adds a single batch after validation. It never leaves a partially
// applied record: on an invalid batch the slice is untouched.
func (s *BatchStore) Append(b Batch) error {
	if !b.Valid() {
		return ErrInvalid
	}
	s.Items = append(s.Items, b)
	return nil
}

// Import validates every item first and only commits them to Items when all of
// them pass. If any item is invalid it returns the first error and leaves the
// store unchanged, so a retried request cannot duplicate the surviving records.
func (s *BatchStore) Import(items []Batch) error {
	for _, item := range items {
		if !item.Valid() {
			return ErrInvalid
		}
	}
	s.Items = append(s.Items, items...)
	return nil
}
