package repository

import (
	"context"
	"log/slog"
	"test_DN/internal/model"

	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository struct {
	DB     *pgxpool.Pool
	Logger *slog.Logger
}

func (r *UserRepository) GetByID(ctx context.Context, id int64) (*model.User, error) {
	u := &model.User{}
	err := r.DB.QueryRow(ctx, "SELECT id, username, points, referrer FROM users WHERE id=$1", id).
		Scan(&u.ID, &u.Username, &u.Points, &u.Referrer)
	if err != nil {
		r.Logger.Warn("user not found", "id", id, "error", err)
		return nil, err
	}
	return u, nil
}

func (r *UserRepository) TopUsers(ctx context.Context) ([]*model.User, error) {
	rows, err := r.DB.Query(ctx, "SELECT id, username, points FROM users ORDER BY points DESC LIMIT 10")
	if err != nil {
		r.Logger.Error("failed to get top users", "error", err)
		return nil, err
	}
	defer rows.Close()

	var users []*model.User
	for rows.Next() {
		u := &model.User{}
		err = rows.Scan(&u.ID, &u.Username, &u.Points)
		if err != nil {
			r.Logger.Error("row scan failed", "error", err)
			return nil, err
		}
		users = append(users, u)
	}
	return users, nil
}

func (r *UserRepository) AddReferrer(ctx context.Context, userID, referrerID int64) error {
	_, err := r.DB.Exec(ctx, "UPDATE users SET referrer=$1 WHERE id=$2", referrerID, userID)
	if err != nil {
		r.Logger.Error("add referrer failed", "userID", userID, "referrerID", referrerID, "error", err)
		return err
	}
	return nil
}

func (r *UserRepository) UpdatePoints(ctx context.Context, userID int64, points int) error {
	_, err := r.DB.Exec(ctx, "UPDATE users SET points=points + $1 WHERE id=$2", points, userID)
	if err != nil {
		r.Logger.Error("update points failed", "userID", userID, "points", points, "error", err)
		return err
	}
	return nil
}
