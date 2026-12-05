package middleware

import (
	"log"
	"net/http"
	"time"
)

type responseRecorder struct {
	http.ResponseWriter
	status, bytes int
}

func (responseWriter *responseRecorder) Unwrap() http.ResponseWriter {
	return responseWriter.ResponseWriter
}
func (responseWriter *responseRecorder) WriteHeader(status int) {
	if responseWriter.status != 0 {
		return
	}
	if status >= 100 && status < 200 && status != 101 {
		responseWriter.ResponseWriter.WriteHeader(status)
		return
	}
	responseWriter.status = status
	responseWriter.ResponseWriter.WriteHeader(status)
}
func (responseWriter *responseRecorder) Write(data []byte) (int, error) {
	if responseWriter.status == 0 {
		responseWriter.WriteHeader(http.StatusOK)
	}
	bytesWritten, operationError := responseWriter.ResponseWriter.Write(data)
	responseWriter.bytes += bytesWritten
	return bytesWritten, operationError
}

// LogAPI logs HTTP metadata without logging request bodies or query strings.
func LogAPI(next http.Handler) http.Handler {
	return http.HandlerFunc(func(responseWriter http.ResponseWriter, request *http.Request) {
		started := time.Now()
		recorder := &responseRecorder{ResponseWriter: responseWriter}
		defer func() {
			status := recorder.status
			if status == 0 {
				status = http.StatusOK
			}
			log.Printf("api method=%s path=%q status=%d bytes=%d duration=%s remote=%q", request.Method, request.URL.Path, status, recorder.bytes, time.Since(started), request.RemoteAddr)
		}()
		next.ServeHTTP(recorder, request)
	})
}
