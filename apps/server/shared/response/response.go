// Package response provides the JSON envelope shared by every endpoint.
package response

import (
	"encoding/json"
	"log"
	"net/http"
)

// Envelope is the JSON shape returned by every endpoint.
type Envelope struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}

// Write sets the Content-Type header, writes statusCode, then encodes an
// Envelope as the body. A nil data value encodes as JSON null. Because the
// status line is already sent when encoding runs, an encoding failure is only
// logged.
func Write(w http.ResponseWriter, statusCode int, success bool, message string, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(statusCode)

	env := Envelope{Success: success, Message: message, Data: data}
	if err := json.NewEncoder(w).Encode(env); err != nil {
		log.Printf("response: failed to encode envelope: %v", err)
	}
}
