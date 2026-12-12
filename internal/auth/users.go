// Package auth holds the credential and session stores used to log neighbors in.
package auth

import (
	"errors"
	"sync"

	"golang.org/x/crypto/bcrypt"
)

var ErrUserExists = errors.New("auth: user already exists")

// dummyHash is compared against when a username is unknown, so that a failed
// lookup takes about as long as a wrong password and doesn't reveal which
// usernames exist.
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("not-a-real-password"), bcrypt.DefaultCost)

// MemoryUserStore keeps bcrypt password hashes in memory.
type MemoryUserStore struct {
	mu     sync.RWMutex
	hashes map[string][]byte
}

func NewMemoryUserStore() *MemoryUserStore {
	return &MemoryUserStore{hashes: make(map[string][]byte)}
}

func (s *MemoryUserStore) Add(username, password string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.hashes[username]; ok {
		return ErrUserExists
	}
	s.hashes[username] = hash
	return nil
}

// Authenticate reports whether password is correct for username.
func (s *MemoryUserStore) Authenticate(username, password string) bool {
	s.mu.RLock()
	hash, ok := s.hashes[username]
	s.mu.RUnlock()
	if !ok {
		hash = dummyHash
	}
	match := bcrypt.CompareHashAndPassword(hash, []byte(password)) == nil
	return ok && match
}
