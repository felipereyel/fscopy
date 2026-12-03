package store

import (
	"errors"

	"goth/internal/models"
)

var ErrNotFound = errors.New("not found")

type Store interface {
	CreateTask(task models.Task) error
	RetrieveTaskById(taskId string) (models.Task, error)
	UpdateTask(task models.Task) error
	DeleteTask(taskId string) error
	ListTasks() ([]models.Task, error)
}
