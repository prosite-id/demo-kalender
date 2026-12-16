package usecase

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/prosite-id/demo-kalender/backend/internal/entity"
	"github.com/prosite-id/demo-kalender/backend/internal/repo"
)

// EventService implements Event on top of a repository.
type EventService struct {
	events repo.Events
	now    func() time.Time
}

var _ Event = (*EventService)(nil)

// NewEventService returns the event use cases. now is a parameter so tests control the clock.
func NewEventService(events repo.Events, now func() time.Time) *EventService {
	return &EventService{events: events, now: now}
}

// Create validates the input, assigns an id, and stores the event.
func (s *EventService) Create(ctx context.Context, title, description, date string) (entity.Event, error) {
	if err := entity.Validate(title, description, date); err != nil {
		return entity.Event{}, err
	}
	id, err := newID()
	if err != nil {
		return entity.Event{}, fmt.Errorf("EventService - Create - newID: %w", err)
	}
	e := entity.Event{
		ID:          id,
		Title:       strings.TrimSpace(title),
		Description: description,
		Date:        date,
		CreatedAt:   s.now().UTC(),
	}
	if err := s.events.Insert(ctx, e); err != nil {
		return entity.Event{}, fmt.Errorf("EventService - Create - Insert: %w", err)
	}
	return e, nil
}

// ListMonth returns the events of one month (YYYY-MM), ordered by date.
func (s *EventService) ListMonth(ctx context.Context, month string) ([]entity.Event, error) {
	if err := entity.ValidateMonth(month); err != nil {
		return nil, err
	}
	events, err := s.events.ListByMonth(ctx, month)
	if err != nil {
		return nil, fmt.Errorf("EventService - ListMonth - ListByMonth: %w", err)
	}
	return events, nil
}

// Delete removes one event. The error matches entity.ErrNotFound when the id is unknown.
func (s *EventService) Delete(ctx context.Context, id string) error {
	if err := s.events.Delete(ctx, id); err != nil {
		return fmt.Errorf("EventService - Delete: %w", err)
	}
	return nil
}

func newID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
