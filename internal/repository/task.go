package repository

import (
	"context"
	"log/slog"
	"test_DN/internal/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

type TaskRepository struct {
	DB     *pgxpool.Pool
	Logger *slog.Logger
}

func (r *TaskRepository) GetTaskByName(ctx context.Context, name string) (*model.Task, error) {
	var t model.Task
	err := r.DB.QueryRow(ctx, "SELECT id, name, reward FROM tasks WHERE name=$1", name).Scan(&t.ID, &t.Name, &t.Reward)
	if err != nil {
		r.Logger.Error("task not found", "name", name, "error", err)
		return nil, err
	}
	return &t, nil
}
