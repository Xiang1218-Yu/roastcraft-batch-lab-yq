package lab029

import "errors"

type Batch struct{ ID string }

var ErrInvalid = errors.New("invalid batch")
