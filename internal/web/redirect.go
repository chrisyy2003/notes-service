package web

import (
	"net/http"
)

// Redirect continues to the next path after sign-in.
func Redirect(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, r.URL.Query().Get("next"), http.StatusFound)
}
