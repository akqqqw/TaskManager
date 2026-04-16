package service

import (
	"TaskManager/internal/models"
	"TaskManager/internal/repository"
	"errors"
	"strings"
)

type TaskService struct {
	repo *repository.TaskRepository
}

func NewTaskService(taskRepository *repository.TaskRepository) *TaskService {
	return &TaskService{
		repo: taskRepository,
	}
}

func (s *TaskService) CreateTask(title string) (models.Task, error) {
	if strings.TrimSpace(title) == "" {
		return models.Task{}, errors.New("title is empty")
	}

	return s.repo.Create(title)
}

func (s *TaskService) GetTasks() []models.Task {

	return s.repo.GetTasks()
}

func (s *TaskService) DeleteTask(id int) error {
	if id <= 0 {
		return errors.New("Invalid id")
	}

	return s.repo.DeleteTask(id)
}
