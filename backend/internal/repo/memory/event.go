// Package memory keeps events in process memory. It is the store until a database is added.
package memory

import (
	"context"
	"sort"
	"strings"
	"sync"

	"github.com/prosite-id/demo-kalender/backend/internal/entity"
	"github.com/prosite-id/demo-kalender/backend/internal/repo"
)

// Events is an in-memory repo.Events. It is safe for concurrent use.
type Events struct {
	mu   sync.RWMutex
	byID map[string]entity.Event
}

var _ repo.Events = (*Events)(nil)

// NewEvents returns an empty store.
func NewEvents() *Events {
	return &Events{byID: make(map[string]entity.Event)}
}

// Insert stores the event under its id.
func (s *Events) Insert(_ context.Context, e entity.Event) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.byID[e.ID] = e
	return nil
}

// ListByMonth returns the events whose date starts with the month (YYYY-MM).
func (s *Events) ListByMonth(_ context.Context, month string) ([]entity.Event, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]entity.Event, 0)
	for _, e := range s.byID {
		if strings.HasPrefix(e.Date, month) {
			out = append(out, e)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Date != out[j].Date {
			return out[i].Date < out[j].Date
		}
		return out[i].CreatedAt.Before(out[j].CreatedAt)
	})
	return out, nil
}

// Delete removes the event, or returns entity.ErrNotFound.
func (s *Events) Delete(_ context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.byID[id]; !ok {
		return entity.ErrNotFound
	}
	delete(s.byID, id)
	return nil
}
