package response

import (
	"encoding/json"
	"net/http"
)

func Success(responseWriter http.ResponseWriter, statusCode int, data any) {
	writeJSON(responseWriter, statusCode, data)
}

func writeJSON(responseWriter http.ResponseWriter, statusCode int, data any) {
	responseWriter.Header().Set("Content-Type", "application/json")
	responseWriter.Header().Set("Cache-Control", "no-store")
	responseWriter.WriteHeader(statusCode)
	_ = json.NewEncoder(responseWriter).Encode(data)
}
