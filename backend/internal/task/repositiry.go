package task

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) FindAll(ctx context.Context) ([]Task, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, title, is_done, created_at
		FROM tasks
		ORDER BY id DESC
	`)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var tasks []Task

	for rows.Next() {
		var t Task
		if err := rows.Scan(&t.ID, &t.Title, &t.IsDone, &t.CreatedAt); err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}

	return tasks, nil
}

func (r *Repository) Create(ctx context.Context, title string) (*Task, error) {
	query := `
		INSERT INTO tasks (title)
		VALUES ($1)
		RETURNING id, title, is_done, created_at
	`

	var task Task
	err := r.db.QueryRow(ctx, query, title).Scan(&task.ID, &task.Title, &task.IsDone, &task.CreatedAt)
	if err != nil {
		return nil, err
	}

	return &task, nil
}

func (r *Repository) UpdateByID(
	ctx context.Context,
	id int,
	title string,
	isDone bool,
) error {
	query := `
		UPDATE tasks
		SET title = $1,
			is_done = $2
		WHERE id = $3
	`

	_, err := r.db.Exec(ctx, query, title, isDone, id)
	return err
}