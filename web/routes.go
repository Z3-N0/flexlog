package web

import (
	"net/http"

	"github.com/Z3-N0/flexlog/v2/web/handlers"
)

// Routes registers all HTTP routes and returns the handler.
func (a *App) Routes() http.Handler {
	h := handlers.New(a)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /", h.HandleIndex)
	mux.HandleFunc("GET /layout", h.HandleLayout)
	mux.HandleFunc("POST /query", h.HandleQuery)
	mux.HandleFunc("GET /status", h.HandleStatus)
	mux.HandleFunc("GET /raw", h.HandleRaw)
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(StaticFS)))

	return mux
}
