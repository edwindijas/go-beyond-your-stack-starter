// Package middleware provides global HTTP middleware and a composition helper.
package middleware

import (
	"log"
	"net/http"
	"time"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/shared/response"
)

// Middleware wraps an http.Handler with additional behavior.
type Middleware func(http.Handler) http.Handler

// statusWriter records the status code and whether a response has started.
type statusWriter struct {
	http.ResponseWriter
	status      int
	wroteHeader bool
}

func (w *statusWriter) WriteHeader(code int) {
	if !w.wroteHeader {
		w.status = code
		w.wroteHeader = true
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusWriter) Write(b []byte) (int, error) {
	if !w.wroteHeader {
		w.status = http.StatusOK
		w.wroteHeader = true
	}
	return w.ResponseWriter.Write(b)
}

// Unwrap lets http.ResponseController reach the underlying writer.
func (w *statusWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

// Logging logs the method, path, status code and duration of each request.
// If a downstream handler panics, the request is logged with status 500 (when
// no response was started) and the panic is re-raised for Recovery to handle.
func Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}

		defer func() {
			rec := recover()
			if rec != nil && !sw.wroteHeader {
				sw.status = http.StatusInternalServerError
			}
			log.Printf("%s %s %d %s", r.Method, r.URL.Path, sw.status, time.Since(start))
			if rec != nil {
				panic(rec)
			}
		}()

		next.ServeHTTP(sw, r)
	})
}

// Recovery recovers a panic from next, logs the panic value and writes a 500
// Envelope with success=false if no response has been started yet.
func Recovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}

		defer func() {
			rec := recover()
			if rec == nil {
				return
			}
			if rec == http.ErrAbortHandler {
				panic(rec)
			}
			log.Printf("panic recovered: %v", rec)
			if !sw.wroteHeader {
				response.Write(sw, http.StatusInternalServerError, false, "Internal server error", nil)
			}
		}()

		next.ServeHTTP(sw, r)
	})
}

// Chain applies mws to h so that Chain(h, A, B) behaves as A(B(h)); the first
// middleware is outermost.
func Chain(h http.Handler, mws ...Middleware) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}
