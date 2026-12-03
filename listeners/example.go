package listeners

import (
	"context"
	"log/slog"

	"github.com/qalainau/asaka-demo/events"
)

func HandleExample(ctx context.Context, e events.ExampleEvent) error {
	slog.InfoContext(ctx, "Example event received", "id", e.ID)

	return nil
}
