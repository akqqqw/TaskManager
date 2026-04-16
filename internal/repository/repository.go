package repository

import (
	"TaskManager/internal/models"
	"errors"
)

type TaskRepository struct {
	tasks  map[int]models.Task
	nextId int
}

func NewTaskRepository() *TaskRepository {
	return &TaskRepository{
		tasks:  make(map[int]models.Task),
		nextId: 1,
	}
}

func (t *TaskRepository) Create(title string) (models.Task, error) {

	task := models.Task{
		ID:        t.nextId,
		Title:     title,
		Completed: false,
	}

	t.tasks[t.nextId] = task
	t.nextId++

	return task, nil
}

func (t *TaskRepository) GetTasks() []models.Task {
	var buffer []models.Task

	for _, task := range t.tasks {
		buffer = append(buffer, task)
	}

	return buffer
}

func (t *TaskRepository) DeleteTask(id int) error {

	if _, ok := t.tasks[id]; !ok {
		return errors.New("task not found")
	}

	delete(t.tasks, id)

	return nil
}
