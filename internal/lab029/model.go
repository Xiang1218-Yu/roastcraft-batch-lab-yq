package lab029

import "errors"

type Batch struct{ ID string }

// Valid reports whether a batch is acceptable for import. A record needs a
// non-empty identifier; the sentinel "bad" is treated as an explicit invalid
// record for tests and demos.
func (b Batch) Valid() bool {
	return b.ID != "" && b.ID != "bad"
}

var ErrInvalid = errors.New("invalid batch")
