package charging

import (
	"context"
	"fmt"
)

type TaskRecorder interface {
	Commit(context.Context) error
	Publish(context.Context, string) error
}

func RunTask(ctx context.Context, r TaskRecorder) error {
	if err := r.Publish(ctx, "verified"); err != nil {
		return fmt.Errorf("publish task: %w", err)
	}
	if err := r.Commit(ctx); err != nil {
		return fmt.Errorf("commit task: %w", err)
	}
	return nil
}
