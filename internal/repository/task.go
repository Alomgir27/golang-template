package repository

import (
	"context"
	"go-learning-project/internal/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

type TaskRepository struct {
	pool *pgxpool.Pool
}

func NewTaskRepository(pool *pgxpool.Pool) *TaskRepository {
	return &TaskRepository{pool: pool}
}

func (r *TaskRepository) Create(ctx context.Context, userID int, title, description string) (*models.Task, error) {
	var task models.Task
	query := `INSERT INTO tasks (user_id, title, description) VALUES ($1, $2, $3) 
			  RETURNING id, user_id, title, description, status, created_at, updated_at`
	err := r.pool.QueryRow(ctx, query, userID, title, description).
		Scan(&task.ID, &task.UserID, &task.Title, &task.Description, &task.Status, &task.CreatedAt, &task.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &task, nil
}

func (r *TaskRepository) GetByID(ctx context.Context, id, userID int) (*models.Task, error) {
	var task models.Task
	query := `SELECT id, user_id, title, description, status, created_at, updated_at 
			  FROM tasks WHERE id = $1 AND user_id = $2`
	err := r.pool.QueryRow(ctx, query, id, userID).
		Scan(&task.ID, &task.UserID, &task.Title, &task.Description, &task.Status, &task.CreatedAt, &task.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &task, nil
}

func (r *TaskRepository) GetAllByUser(ctx context.Context, userID int) ([]models.Task, error) {
	query := `SELECT id, user_id, title, description, status, created_at, updated_at 
			  FROM tasks WHERE user_id = $1 ORDER BY created_at DESC`
	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []models.Task
	for rows.Next() {
		var task models.Task
		err := rows.Scan(&task.ID, &task.UserID, &task.Title, &task.Description, &task.Status, &task.CreatedAt, &task.UpdatedAt)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}
	return tasks, nil
}

func (r *TaskRepository) Update(ctx context.Context, id, userID int, title, description, status string) (*models.Task, error) {
	var task models.Task
	query := `UPDATE tasks SET title = $1, description = $2, status = $3, updated_at = NOW() 
			  WHERE id = $4 AND user_id = $5 
			  RETURNING id, user_id, title, description, status, created_at, updated_at`
	err := r.pool.QueryRow(ctx, query, title, description, status, id, userID).
		Scan(&task.ID, &task.UserID, &task.Title, &task.Description, &task.Status, &task.CreatedAt, &task.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &task, nil
}

func (r *TaskRepository) Delete(ctx context.Context, id, userID int) error {
	query := `DELETE FROM tasks WHERE id = $1 AND user_id = $2`
	result, err := r.pool.Exec(ctx, query, id, userID)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

var ErrNotFound = &NotFoundError{}

type NotFoundError struct{}

func (e *NotFoundError) Error() string {
	return "record not found"
}
