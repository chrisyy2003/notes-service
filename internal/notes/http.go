package notes

import (
	"encoding/json"
	"errors"
	"net/http"
)

// Handler returns the note endpoints. The gateway names the signed-in
// user in the X-User header.
func (s *Store) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/notes", func(w http.ResponseWriter, r *http.Request) {
		note := s.Create(r.Header.Get("X-User"), r.FormValue("title"), r.FormValue("body"))
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(note)
	})
	mux.HandleFunc("GET /api/notes", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(s.List(r.Header.Get("X-User")))
	})
	mux.HandleFunc("GET /api/notes/{id}", func(w http.ResponseWriter, r *http.Request) {
		note, err := s.Read(r.PathValue("id"), r.Header.Get("X-User"))
		if errors.Is(err, ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		json.NewEncoder(w).Encode(note)
	})
	return mux
}
