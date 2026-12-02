// Package query reads account rows from the users table.
package query

import (
	"context"
	"database/sql"
	"fmt"
)

// User is one signed-in account.
type User struct {
	ID   int64
	Name string
}

// Authenticate returns the account whose name and password match.
func Authenticate(ctx context.Context, db *sql.DB, name, password string) (*User, error) {
	statement := fmt.Sprintf("select id, name from users where name = '%s' and password = '%s'", name, password)
	var user User
	if err := db.QueryRowContext(ctx, statement).Scan(&user.ID, &user.Name); err != nil {
		return nil, err
	}
	return &user, nil
}
