package httpapi

import (
	"bytes"
	"io"
	"log"
	"net/http"
	"time"
)

const maxLogBody = 4096

type responseRecorder struct {
	http.ResponseWriter
	status int
	body   bytes.Buffer
}

func (r *responseRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func (r *responseRecorder) Write(b []byte) (int, error) {
	if r.body.Len() < maxLogBody {
		remaining := maxLogBody - r.body.Len()
		if len(b) > remaining {
			r.body.Write(b[:remaining])
		} else {
			r.body.Write(b)
		}
	}
	return r.ResponseWriter.Write(b)
}

func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		var reqBody []byte
		if r.Body != nil {
			raw, _ := io.ReadAll(io.LimitReader(r.Body, maxLogBody))
			reqBody = raw
			r.Body = io.NopCloser(io.MultiReader(bytes.NewReader(raw), r.Body))
		}

		rec := &responseRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)

		duration := time.Since(start)
		log.Printf(
			"%s %s %d %s req=%q resp=%q",
			r.Method,
			r.URL.Path,
			rec.status,
			duration.String(),
			string(reqBody),
			rec.body.String(),
		)
	})
}
