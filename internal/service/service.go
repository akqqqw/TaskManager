package service

import (
	"TaskManager/internal/repository"
	"errors"
)

type TaskService struct {
	repo repository.TaskRepository
}

func (s *TaskService) CreateTask(title string) error {
	if title == "" {
		return errors.New("empty title")
	}

	return s.repo.Create(title)
}

func (s *TaskService) GetTasks() error {

	return s.repo.GetTasks()
}
