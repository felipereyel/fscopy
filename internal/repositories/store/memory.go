package store

import (
	"sync"

	"goth/internal/models"
)

type memoryStore struct {
	mu    sync.RWMutex
	tasks map[string]models.Task
}

func New() Store {
	return &memoryStore{
		tasks: make(map[string]models.Task),
	}
}

func (s *memoryStore) CreateTask(task models.Task) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.tasks[task.Id] = task
	return nil
}

func (s *memoryStore) ListTasks() ([]models.Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tasks := make([]models.Task, 0, len(s.tasks))
	for _, task := range s.tasks {
		tasks = append(tasks, task)
	}

	return tasks, nil
}

func (s *memoryStore) RetrieveTaskById(taskId string) (models.Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	task, ok := s.tasks[taskId]
	if !ok {
		return models.EmptyTask, ErrNotFound
	}

	return task, nil
}

func (s *memoryStore) DeleteTask(taskId string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.tasks, taskId)
	return nil
}

func (s *memoryStore) UpdateTask(task models.Task) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.tasks[task.Id] = task
	return nil
}
