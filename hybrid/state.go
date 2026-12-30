// Package hybrid combines emir-go's CLI parser with interactive TUI commands,
// sharing state across both modes with automatic non-TTY fallback.
package hybrid

import (
	"slices"
	"sort"
	"sync"
)

// State is a concurrency-safe key-value store shared between CLI actions and
// interactive TUI commands within a HybridCLI session.
type State struct {
	mu   sync.RWMutex
	data map[string]any
}

// NewState creates an empty shared State store.
func NewState() *State {
	return &State{data: make(map[string]any)}
}

// Set stores value under key.
func (s *State) Set(key string, value any) {
	s.mu.Lock()
	if s.data == nil {
		s.data = make(map[string]any)
	}
	s.data[key] = value
	s.mu.Unlock()
}

// Get retrieves the value stored under key and whether it exists.
func (s *State) Get(key string) (any, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.data[key]
	return v, ok
}

// Delete removes key from the state store.
func (s *State) Delete(key string) {
	s.mu.Lock()
	delete(s.data, key)
	s.mu.Unlock()
}

// Has reports whether key exists in the state store.
func (s *State) Has(key string) bool {
	_, ok := s.Get(key)
	return ok
}

// Keys returns the sorted list of stored keys.
func (s *State) Keys() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	keys := make([]string, 0, len(s.data))
	for k := range s.data {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// Snapshot returns a shallow copy of all stored key-value pairs.
func (s *State) Snapshot() map[string]any {
	s.mu.RLock()
	defer s.mu.RUnlock()
	cp := make(map[string]any, len(s.data))
	for k, v := range s.data {
		if ss, ok := v.([]string); ok {
			cp[k] = slices.Clone(ss)
		} else {
			cp[k] = v
		}
	}
	return cp
}

// GetAs retrieves a typed value from State. Returns the zero value and false
// if the key is missing or holds a different type.
func GetAs[T any](s *State, key string) (T, bool) {
	var zero T
	if s == nil {
		return zero, false
	}
	raw, ok := s.Get(key)
	if !ok {
		return zero, false
	}
	typed, ok := raw.(T)
	if !ok {
		return zero, false
	}
	return typed, true
}
