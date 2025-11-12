package service

import (
	"context"
	"test_DN/internal/model"
	"test_DN/internal/repository"
)

type UserService struct {
	UserRepo *repository.UserRepository
	TaskRepo *repository.TaskRepository
}

func (s *UserService) GetUserStatus(ctx context.Context, id int64) (*model.User, error) {
	return s.UserRepo.GetByID(ctx, id)
}

func (s *UserService) GetLeaderboard(ctx context.Context) ([]*model.User, error) {
	return s.UserRepo.TopUsers(ctx)
}

// CompleteTask выполняет задание и начисляет поинты в зависимости от имени задания
func (s *UserService) CompleteTask(ctx context.Context, userID int64, taskName string) (int, error) {
	task, err := s.TaskRepo.GetTaskByName(ctx, taskName)
	if err != nil {
		return 0, err
	}
	err = s.UserRepo.UpdatePoints(ctx, userID, task.Reward)
	if err != nil {
		return 0, err
	}
	return task.Reward, nil
}

func (s *UserService) AddReferrer(ctx context.Context, userID, referrerID int64) error {
	return s.UserRepo.AddReferrer(ctx, userID, referrerID)
}
