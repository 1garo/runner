package httpapi

import "net/http"

// Server owns the HTTP API wiring.
type Server struct {
	Handler http.Handler
}

// NewServer builds an HTTP server wrapper.
func NewServer(handler http.Handler) *Server {
	return &Server{Handler: handler}
}
