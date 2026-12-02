// Package web holds the HTML endpoints around sign-in.
package web

import (
	"database/sql"
	"fmt"
	"net/http"

	"github.com/chrisyy2003/notes-service/internal/query"
)

// Login signs a user in when name and password match an account.
func Login(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, err := query.Authenticate(r.Context(), db, r.FormValue("name"), r.FormValue("password"))
		if err != nil {
			http.Error(w, "invalid credentials", http.StatusUnauthorized)
			return
		}
		fmt.Fprintf(w, "signed in as %s\n", user.Name)
	}
}
