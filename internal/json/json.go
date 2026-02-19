package json

import (
	"encoding/json"
	"net/http"
)

type Envelope map[string]any

// WriteJSON outputs pretty-printed, enveloped JSON.
func WriteJSON(w http.ResponseWriter, status int, payload Envelope) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ") // perfect formatted JSON

	return enc.Encode(payload)
}

// Success wraps successful responses.
func Success(w http.ResponseWriter, data any) error {
	return WriteJSON(w, http.StatusOK, Envelope{
		"status": "success",
		"data":   data,
	})
}

// Error wraps error responses.
func Error(w http.ResponseWriter, status int, message string) error {
	return WriteJSON(w, status, Envelope{
		"status": "error",
		"error": Envelope{
			"message": message,
		},
	})
}
