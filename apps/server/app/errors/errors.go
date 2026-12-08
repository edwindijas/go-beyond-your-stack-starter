// Package apperrors defines application errors and maps them to HTTP responses.
package apperrors

import (
	"errors"
	"fmt"
	"log"
	"net/http"

	"github.com/edwindijas/go-beyond-your-stack/apps/server/shared/response"
)

// AppError carries an HTTP status code and a client-safe message. Err holds
// the internal cause, which is never sent to the client.
type AppError struct {
	StatusCode int
	Message    string
	Err        error
	// Data is written as the envelope data. It is nil for most errors.
	Data any
}

// New builds an AppError. cause may be nil.
func New(statusCode int, message string, cause error) *AppError {
	return &AppError{StatusCode: statusCode, Message: message, Err: cause}
}

// NewWithData builds an AppError that also writes data in the envelope.
func NewWithData(statusCode int, message string, data any, cause error) *AppError {
	return &AppError{StatusCode: statusCode, Message: message, Err: cause, Data: data}
}

// Error implements the error interface.
func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%d %s: %v", e.StatusCode, e.Message, e.Err)
	}
	return fmt.Sprintf("%d %s", e.StatusCode, e.Message)
}

// Unwrap returns the internal cause.
func (e *AppError) Unwrap() error {
	return e.Err
}

// WriteError writes err as a Response_Envelope. An *AppError (found with
// errors.As) is written with its status code and message. Any other error is
// logged and written as 500 "Internal server error".
func WriteError(w http.ResponseWriter, err error) {
	var appErr *AppError
	if errors.As(err, &appErr) {
		if appErr.Err != nil {
			log.Printf("apperrors: %v", appErr)
		}
		response.Write(w, appErr.StatusCode, false, appErr.Message, appErr.Data)
		return
	}
	log.Printf("apperrors: unhandled error: %v", err)
	response.Write(w, http.StatusInternalServerError, false, "Internal server error", nil)
}
