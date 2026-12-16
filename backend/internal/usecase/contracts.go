// Package usecase implements the calendar's business logic. The HTTP layer depends only on the Event interface.
package usecase

import (
	"context"

	"github.com/prosite-id/demo-kalender/backend/internal/entity"
)

// Event is what the calendar can do with events.
type Event interface {
	Create(ctx context.Context, title, description, date string) (entity.Event, error)
	ListMonth(ctx context.Context, month string) ([]entity.Event, error)
	Delete(ctx context.Context, id string) error
}
