package migrations

import (
	"context"

	"go.laravel.com/db"
)

func addChangesToActivityLogs(ctx context.Context) error {
	_, err := db.From(ctx).ExecContext(ctx, `ALTER TABLE "activity_logs" ADD COLUMN IF NOT EXISTS "changes" JSONB`)
	return err
}
