package middleware

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLogAPI(test *testing.T) {
	for _, testCase := range []struct {
		name   string
		status int
		body   string
	}{
		{"implicit status", 200, "ok"}, {"validation error", 400, "invalid"}, {"empty response", 200, ""},
	} {
		test.Run(testCase.name, func(test *testing.T) {
			var output bytes.Buffer
			previous := log.Writer()
			log.SetOutput(&output)
			defer log.SetOutput(previous)
			handler := LogAPI(http.HandlerFunc(func(responseWriter http.ResponseWriter, request *http.Request) {
				if testCase.status != 200 {
					responseWriter.WriteHeader(testCase.status)
				}
				if testCase.body != "" {
					_, _ = responseWriter.Write([]byte(testCase.body))
				}
			}))
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest("GET", "/api/photos?token=secret", nil))
			if response.Code != testCase.status || response.Body.String() != testCase.body {
				test.Fatalf("unexpected response: %d %q", response.Code, response.Body.String())
			}
			line := output.String()
			if !strings.Contains(line, "method=GET") || !strings.Contains(line, `path="/api/photos"`) || !strings.Contains(line, "duration=") {
				test.Fatalf("missing request fields: %s", line)
			}
			if strings.Contains(line, "secret") {
				test.Fatalf("query string leaked: %s", line)
			}
		})
	}
}
