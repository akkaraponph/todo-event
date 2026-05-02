package adapter

import (
	"context"
	"log/slog"

	"todoe/domain/task/domain"
	"todoe/domain/task/port"
	"todoe/internal/event"
)

func NewSaveHandler(repo port.Repository) event.HandlerFunc {
	return func(ctx context.Context, e event.Event) error {
		task, ok := e.Payload.(domain.Task)
		if !ok {
			return nil
		}
		return repo.Save(ctx, task).Error()
	}
}

func NewAuditHandler() event.HandlerFunc {
	return func(ctx context.Context, e event.Event) error {
		task, ok := e.Payload.(domain.Task)
		if !ok {
			return nil
		}
		slog.Info("Audit log - Task created", "id", task.ID.Hex(), "title", task.Title, "status", task.Status)
		// In real application, this would be a call to an external logging service or database.
		// Here we just print to console for demonstration.
		return nil
	}
}
