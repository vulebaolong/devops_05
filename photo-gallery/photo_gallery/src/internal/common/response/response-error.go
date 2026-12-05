package response

import (
	"log"
	"net/http"
)

func Error(responseWriter http.ResponseWriter, statusCode int, message string, details map[string]string, operationError error) {
	if operationError != nil {
		log.Printf("api error status=%d message=%q error=%v", statusCode, message, operationError)
	} else {
		log.Printf("api error status=%d message=%q", statusCode, message)
	}
	responseData := make(map[string]string, len(details)+1)
	for fieldName, fieldValue := range details {
		responseData[fieldName] = fieldValue
	}
	responseData["error"] = message
	writeJSON(responseWriter, statusCode, responseData)
}
