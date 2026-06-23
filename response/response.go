// =============================================================================
// DO NOT MODIFY THIS FILE — use these helpers in your handler implementations.
// =============================================================================
package response

import (
	"encoding/json"
	"net/http"
)

type Meta struct {
	Page    int `json:"page"`
	PerPage int `json:"per_page"`
	Total   int `json:"total"`
}

func JSON(w http.ResponseWriter, code int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(payload)
}

// Success writes: {"status":true,"data":<data>}
func Success(w http.ResponseWriter, code int, data any) {
	JSON(w, code, map[string]any{"status": true, "data": data})
}

// Paginated writes: {"status":true,"data":<data>,"metadata":<meta>}
func Paginated(w http.ResponseWriter, code int, data any, meta Meta) {
	JSON(w, code, map[string]any{"status": true, "data": data, "metadata": meta})
}

// Error writes: {"status":false,"message":<message>}
func Error(w http.ResponseWriter, code int, message string) {
	JSON(w, code, map[string]any{"status": false, "message": message})
}
