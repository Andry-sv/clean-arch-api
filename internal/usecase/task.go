package usecase

import (
	"context"
	"fmt"
	"local_api/internal/domain"
	"strings"
)

type TaskUseCase struct {
	repo TaskRepository
}

func NewTaskUseCase(r TaskRepository) *TaskUseCase {
	return &TaskUseCase{repo: r}
}

// CreateTask создает новую задачу и сохраняет её вв репозитории
func (uc *TaskUseCase) CreateTask(ctx context.Context, rTitle string) (domain.TaskID, error) {
	title := strings.TrimSpace(rTitle)
	task, err := domain.NewTask(title)
	if err != nil {
		return 0, fmt.Errorf("%w: %w", ErrInvalidInput, err)
	}

	id, err := uc.repo.Create(ctx, task)
	if err != nil {
		return 0, err
	}

	return id, nil
}

// TakeTaskInProgress по id находит задачу в репозитории, переводит статус в "взята в работу" 
// и обновляет данные в репозитории
func (uc *TaskUseCase) TakeTaskInProgress(ctx context.Context, id domain.TaskID, rAssignee string) error {
	assignee := strings.TrimSpace(rAssignee)
	task, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if err = task.TakeInProgress(assignee); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidInput, err)
	}

	if err = uc.repo.Update(ctx, task); err != nil {
		return err
	}

	return nil
}

// CompleteTask по id находит задачу в репозитории, переводит статус в "завершена" 
// и обновляет данные в репозитории
func (uc *TaskUseCase) CompleteTask(ctx context.Context, id domain.TaskID) error {
	task, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if err := task.Complete(); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidInput, err)
	}

	if err := uc.repo.Update(ctx, task); err != nil {
		return err
	}

	return nil
}

// TaskList выдает полный список задач из репозитория
func (uc *TaskUseCase) TaskList(ctx context.Context) ([]*domain.Task, error) {
	list, err := uc.repo.List(ctx)
	if err != nil {
		return nil, err
	}

	return list, nil
}

// GetTaskByID выдает задачу из репозитория по id
func (uc *TaskUseCase) GetTaskByID(ctx context.Context, id domain.TaskID) (*domain.Task, error) {
	task, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return task, nil
}
