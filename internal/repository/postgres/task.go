package repository

import (
	"context"
	"local_api/internal/domain"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresTaskRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresTaskRepository(pool *pgxpool.Pool) *PostgresTaskRepository {
	return &PostgresTaskRepository{pool: pool}
}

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
		return 0, err
	}

	return id, nil
}

func (r *PostgresTaskRepository) Update(ctx context.Context, task *domain.Task) error {
	const q = `
		UPDATE task
		SET status = $1, assignee = $2, date_change = $3
		WHERE id = $4
	`

	if _, err := r.pool.Exec(ctx, q,
		task.Status(), task.Assignee(), task.DateChange(), task.ID()); err != nil {
		return err
	}

	return nil
}

func (r *PostgresTaskRepository) List(ctx context.Context) ([]*domain.Task, error) {
	const q = `
		SELECT id, title, status, assignee, date_change
		FROM task
		ORDER BY date_change DESC
	`
	rows, err := r.pool.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := make([]*domain.Task, 0)
	var task *domain.Task
	var id domain.TaskID
	var title, status, assignee string
	var dateChange time.Time
	for rows.Next() {
		if err := rows.Scan(&id, &title, &status, &assignee, &dateChange); err != nil {
			return nil, err
		}
		if task, err = domain.RestoreTask(id, title, domain.Status(status), assignee, dateChange); err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}

func (r *PostgresTaskRepository) GetByID(ctx context.Context, id domain.TaskID) (*domain.Task, error) {
	const q = `
		SELECT title, status, assignee, date_change
		FROM task
		WHERE id = $1
	`

	var title, status, assignee string
	var dateChange time.Time
	if err := r.pool.QueryRow(ctx, q, id).
		Scan(&title, &status, &assignee, &dateChange); err != nil {
		return nil, err
	}

	task, err := domain.RestoreTask(id, title, domain.Status(status), assignee, dateChange)
	if err != nil {
		return nil, err
	}
	return task, nil
}
