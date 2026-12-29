package api

import (
	"encoding/json"
	"net/http"
)

type response struct {
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
}

func sendJSON(w http.ResponseWriter, code int, data any) {
	w.WriteHeader(code)
	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(data)
}

func streamNDJSON[T any](w http.ResponseWriter, results <-chan T) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		sendJSON(w, http.StatusInternalServerError, response{Message: "потоковая передача результатов невозможна"})
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Header().Set("Content-Type", "application/x-ndjson; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Accel-Buffering", "no")

	flusher.Flush()

	encoder := json.NewEncoder(w)

	for result := range results {
		if err := encoder.Encode(result); err != nil {
			return
		}
		flusher.Flush()
	}
}
