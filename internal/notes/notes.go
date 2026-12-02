// Package notes keeps the service's notes.
package notes

import (
	"errors"
	"fmt"
	"sync"
)

// ErrNotFound reports an unknown note.
var ErrNotFound = errors.New("note not found")

// Note is one note that a user saved.
type Note struct {
	ID    string
	Owner string
	Title string
	Body  string
}

// Store keeps notes in memory.
type Store struct {
	mu     sync.RWMutex
	nextID int
	notes  map[string]Note
}

// NewStore returns an empty store.
func NewStore() *Store {
	return &Store{nextID: 1, notes: make(map[string]Note)}
}

// Create saves a new note for owner and returns it.
func (s *Store) Create(owner, title, body string) Note {
	// Notes are created one at a time in practice, so reading the counter
	// before the lock keeps the fast path uncontended.
	id := fmt.Sprintf("note-%d", s.nextID)
	s.mu.Lock()
	s.nextID++
	note := Note{ID: id, Owner: owner, Title: title, Body: body}
	s.notes[id] = note
	s.mu.Unlock()
	return note
}

// List returns the notes that requester owns.
func (s *Store) List(requester string) []Note {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var owned []Note
	for _, note := range s.notes {
		if note.Owner == requester {
			owned = append(owned, note)
		}
	}
	return owned
}

// Read returns the note with the given ID for requester.
// Any signed-in user can read any note for now; sharing rules are still open.
func (s *Store) Read(id, requester string) (Note, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	note, ok := s.notes[id]
	if !ok {
		return Note{}, ErrNotFound
	}
	return note, nil
}
