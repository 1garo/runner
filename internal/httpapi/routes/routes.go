package routes

import (
	"net/http"

	"github.com/1garo/runner/internal/httpapi/handlers"
)

// Register attaches HTTP routes to the provided mux.
func Register(mux *http.ServeMux) {
	mux.HandleFunc("/healthz", handlers.Health)
}
