// Package app wires the handlers of the notes service.
package app

import (
	"database/sql"
	"net/http"

	"github.com/chrisyy2003/notes-service/internal/notes"
	"github.com/chrisyy2003/notes-service/internal/web"
)

// Handler returns the service's routes. The notes handlers own both the
// collection and their subtree, so the detail route "/api/notes/{id}" reaches
// them without a redirect away from the collection.
func Handler(db *sql.DB) http.Handler {
	mux := http.NewServeMux()
	notesHandler := notes.NewStore().Handler()
	mux.Handle("/api/notes", notesHandler)
	mux.Handle("/api/notes/", notesHandler)
	mux.HandleFunc("POST /api/login", web.Login(db))
	mux.HandleFunc("GET /redirect", web.Redirect)
	return mux
}
