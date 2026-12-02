# notes-service

A small HTTP notes service with no dependencies outside the Go standard library.

## Run

Requires Go 1.24 or later.

Accounts live in SQL tables. Register a `database/sql` driver in your build and
set `NOTES_DB_DRIVER` and `NOTES_DB_DSN` to connect the sign-in endpoint.

```sh
go run .
```

The service listens on `127.0.0.1:8080`.

## Endpoints

| Method | Path              | Purpose                                   |
| ------ | ----------------- | ----------------------------------------- |
| POST   | `/api/login`      | Sign in with `name` and `password`        |
| GET    | `/api/notes`      | List the caller's notes                   |
| POST   | `/api/notes`      | Create a note with `title` and `body`     |
| GET    | `/api/notes/{id}` | Read a note                               |
| GET    | `/redirect?next=…` | Continue after sign-in                  |

The gateway names the signed-in user in the `X-User` header.
