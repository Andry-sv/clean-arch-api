package usecase

import (
	"context"
	"local_api/internal/domain"
)

type TaskRepository interface {
	Create(ctx context.Context, task *domain.Task) (domain.TaskID, error)
	Update(ctx context.Context, task *domain.Task) error
	List(ctx context.Context) ([]*domain.Task, error)
	GetByID(ctx context.Context, id domain.TaskID) (*domain.Task, error)
}
