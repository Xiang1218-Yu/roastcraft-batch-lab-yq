package api

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	appErrors "roastcraft-batch-lab-yq/pkg/errors"
)

func Decode(request *http.Request, target any) error {
	return json.NewDecoder(request.Body).Decode(target)
}

func Encode(writer http.ResponseWriter, status int, data any) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(status)
	_ = json.NewEncoder(writer).Encode(Envelope{Data: data, Generated: time.Now().UTC()})
}

func Fail(writer http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	code := "internal_error"
	message := err.Error()
	if detail, ok := err.(*appErrors.Detail); ok {
		_ = detail.Unwrap()
	}
	if strings.Contains(message, "not found") {
		status, code = http.StatusNotFound, "not_found"
	}
	if appErrors.IsRule(err) || strings.Contains(message, "invalid") || strings.Contains(message, "required") {
		status, code = http.StatusUnprocessableEntity, "rule_rejected"
	}
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(status)
	_ = json.NewEncoder(writer).Encode(Envelope{Error: &APIError{Code: code, Message: message}, Generated: time.Now().UTC()})
}
