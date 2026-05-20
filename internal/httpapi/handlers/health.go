package handlers

import "net/http"

// Health returns a simple liveness response.
func Health(w http.ResponseWriter, r *http.Request) {
	_ = r
	w.WriteHeader(http.StatusOK)
}
