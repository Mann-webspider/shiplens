package ports

import (
	"context"

	"github.com/Mann-webspider/shiplens/internal/core/event"
)

// Repository is the only way anything reaches storage.
type Repository interface {
	SaveEvent(ctx context.Context, e event.Event) error
	Events(ctx context.Context) ([]event.Event, error)
}
