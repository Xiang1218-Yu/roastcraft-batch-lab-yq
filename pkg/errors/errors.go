package errors

import (
	"errors"
	"fmt"
)

var ErrNotFound = errors.New("resource not found")
var ErrConflict = errors.New("state conflict")
var ErrRule = errors.New("domain rule rejected the operation")
var ErrInvalid = errors.New("invalid request")

type Detail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Cause   error  `json:"-"`
}

func New(code string, message string, cause error) *Detail {
	return &Detail{Code: code, Message: message, Cause: cause}
}

func (d *Detail) Error() string {
	if d.Cause == nil {
		return fmt.Sprintf("%s: %s", d.Code, d.Message)
	}
	return fmt.Sprintf("%s: %s: %v", d.Code, d.Message, d.Cause)
}

func (d *Detail) Unwrap() error {
	return d.Cause
}

func IsRule(err error) bool {
	return errors.Is(err, ErrRule) || errors.Is(err, ErrConflict)
}
