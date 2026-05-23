package server

import (
	_ "embed"
	"net/http"

	"github.com/gorilla/mux"
)

//go:embed static/index.html
var indexHTML []byte

// RegisterIndexRoute adds the root index route to the router.
func RegisterIndexRoute(r *mux.Router) {
	r.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write(indexHTML)
	}).Methods("GET")
}
