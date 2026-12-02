// Command notes-service is a small HTTP notes service.
package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	"github.com/chrisyy2003/notes-service/internal/app"
)

func main() {
	// The deployment registers the driver; see README.
	db, err := sql.Open(os.Getenv("NOTES_DB_DRIVER"), os.Getenv("NOTES_DB_DSN"))
	if err != nil {
		log.Fatal(err)
	}
	const address = "127.0.0.1:8080"
	log.Printf("notes-service listening on %s", address)
	log.Fatal(http.ListenAndServe(address, app.Handler(db)))
}
