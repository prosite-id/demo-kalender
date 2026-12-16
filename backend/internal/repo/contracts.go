// Package repo declares what the use cases need from storage. Implementations live in subpackages.
package repo

import (
	"context"

	"github.com/prosite-id/demo-kalender/backend/internal/entity"
)

// Events stores calendar events.
type Events interface {
	Insert(ctx context.Context, e entity.Event) error
	// ListByMonth returns the events of one month (YYYY-MM), ordered by date and then by creation time.
	ListByMonth(ctx context.Context, month string) ([]entity.Event, error)
	// Delete removes an event. It returns entity.ErrNotFound when no event has that id.
	Delete(ctx context.Context, id string) error
}
