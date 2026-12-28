package usecase

import (
	"context"
	"local_api/internal/domain"
	"strings"
)

type TaskUseCase struct {
	repo TaskRepository
}

func NewTaskUseCase(r TaskRepository) *TaskUseCase {
	return &TaskUseCase{repo: r}
}

func (uc *TaskUseCase) Create(ctx context.Context, rTitle string) (*domain.Task, error) {
	title := strings.TrimSpace(rTitle)
	task, err := domain.NewTask(title)
	if err != nil {
		return nil, err
	}

	task, err = uc.repo.Create(ctx, task)
	if err != nil {
		return nil, err
	}

	return task, nil
}

func (uc *TaskUseCase) TakeInProgress(ctx context.Context, task *domain.Task, assignee string) error {
	if err := task.TakeInProgress(assignee); err != nil {
		return err
	}

	if err := uc.repo.Update(ctx, task); err != nil {
		return err
	}

	return nil
}

func (uc *TaskUseCase) Complete(ctx context.Context, task *domain.Task) error {
	if err := task.Complete(); err != nil {
		return err
	}

	if err := uc.repo.Update(ctx, task); err != nil {
		return err
	}

	return nil
}

func (uc *TaskUseCase) List(ctx context.Context) ([]*domain.Task, error) {
	list, err := uc.repo.List(ctx)
	if err != nil {
		return nil, err
	}

	return list, nil
}

func (uc *TaskUseCase) GetByID(ctx context.Context, id domain.TaskID) (*domain.Task, error) {
	task, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return task, nil
}
