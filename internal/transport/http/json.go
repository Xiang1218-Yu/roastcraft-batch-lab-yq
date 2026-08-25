package http

import (
	"encoding/json"
	"net/http"
	"strings"

	"roastcraft-batch-lab-yq/api"
)

func Decode(request *http.Request, target any) error {
	return api.Decode(request, target)
}

func Write(writer http.ResponseWriter, status int, value any) {
	api.Encode(writer, status, value)
}

func Error(writer http.ResponseWriter, err error) {
	api.Fail(writer, err)
}

func Segment(path string, index int) string {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if index < 0 || index >= len(parts) {
		return ""
	}
	return parts[index]
}

func Raw(writer http.ResponseWriter, status int, value any) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(status)
	_ = json.NewEncoder(writer).Encode(value)
}
