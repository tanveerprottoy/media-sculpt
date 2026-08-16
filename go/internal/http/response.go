package http

import (
	"encoding/json"
	"net/http"
)

// writeJSON serializes v as JSON. Errors writing the response are logged by
// the caller; nothing more can be done once the connection is failing.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// writeError writes a JSON error body with a consistent shape.
func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
