package repository

import (
	"context"
	"fmt"
	"local_api/internal/domain"
	"local_api/internal/usecase"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresTaskRepository struct {
	pool *pgxpool.Pool
}

var _ usecase.TaskRepository = (*PostgresTaskRepository)(nil)

func NewPostgresTaskRepository(pool *pgxpool.Pool) *PostgresTaskRepository {
	return &PostgresTaskRepository{pool: pool}
}

// Create создает новую запись в базе данных
func (r *PostgresTaskRepository) Create(ctx context.Context, task *domain.Task) (domain.TaskID, error) {
	const q = `
		INSERT INTO task (title, status, assignee, date_change)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`

	var id domain.TaskID
	if err := r.pool.QueryRow(ctx, q,
		task.Title(), task.Status(), task.Assignee(), task.DateChange()).
		Scan(&id); err != nil {
		return 0, fmt.Errorf("Create error on Scan: %w", err)
	}

	return id, nil
}

// Update обновляет данные о задаче в базе данных
func (r *PostgresTaskRepository) Update(ctx context.Context, task *domain.Task) error {
	const q = `
		UPDATE task
		SET status = $1, assignee = $2, date_change = $3
		WHERE id = $4
	`

	cTag, err := r.pool.Exec(ctx, q,
		task.Status(), task.Assignee(), task.DateChange(), task.ID())
	if err != nil {
		return fmt.Errorf("Update error on Exec: %w", err)
	}
	if cTag.RowsAffected() == 0 {
		return fmt.Errorf("%w: %w", usecase.ErrTaskNotFound, err)
	}

	return nil
}

// List создает полный список типа *domain.Task из записей в базе данных
func (r *PostgresTaskRepository) List(ctx context.Context) ([]*domain.Task, error) {
	const q = `
		SELECT id, title, status, assignee, date_change
		FROM task
		ORDER BY date_change DESC, id ASC
	`
	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("Lits error on Query: %w", err)
	}
	defer rows.Close()

	tasks := make([]*domain.Task, 0)
	var task *domain.Task
	var id domain.TaskID
	var title, status, assignee string
	var dateChange time.Time
	for rows.Next() {
		if err := rows.Scan(&id, &title, &status, &assignee, &dateChange); err != nil {
			return nil, fmt.Errorf("List error on Scan task: %w", err)
		}
		if task, err = domain.RestoreTask(id, title, domain.Status(status), assignee, dateChange); err != nil {
			return nil, fmt.Errorf("RestoreTask from repository: %w", err)
		}
		tasks = append(tasks, task)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("List error on read pgx rows: %w", err)
	}

	return tasks, nil
}

// GetByID возвращает *domain.Task из записи в базе данных, найденную по переданному id
func (r *PostgresTaskRepository) GetByID(ctx context.Context, id domain.TaskID) (*domain.Task, error) {
	const q = `
		SELECT id, title, status, assignee, date_change
		FROM task
		WHERE id = $1
	`

	var title, status, assignee string
	var dateChange time.Time
	if err := r.pool.QueryRow(ctx, q, id).
		Scan(&id, &title, &status, &assignee, &dateChange); err != nil {
		return nil, fmt.Errorf("%w: %w", usecase.ErrTaskNotFound, err)
	}

	task, err := domain.RestoreTask(id, title, domain.Status(status), assignee, dateChange)
	if err != nil {
		return nil, fmt.Errorf("RestoreTask from repository: %w", err)
	}
	return task, nil
}
