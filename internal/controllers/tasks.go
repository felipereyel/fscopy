package controllers

import (
	"errors"
	"goth/internal/models"
	"goth/internal/repositories/store"

	"github.com/gofiber/fiber/v3"
)

type TaskController struct {
	storeRepo store.Store
}

func NewTaskController(storeRepo store.Store) *TaskController {
	return &TaskController{
		storeRepo: storeRepo,
	}
}

func (tc *TaskController) CreateTask() (models.Task, error) {
	task := models.Task{
		Id:          models.GenerateId(),
		Title:       "New Task",
		Description: "New Task Description",
	}
	return task, tc.storeRepo.CreateTask(task)
}

func (tc *TaskController) ListTasks() ([]models.Task, error) {
	return tc.storeRepo.ListTasks()
}

func (tc *TaskController) RetrieveTask(taskId string) (models.Task, error) {
	task, err := tc.storeRepo.RetrieveTaskById(taskId)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return models.EmptyTask, fiber.ErrNotFound
		}

		return models.EmptyTask, err
	}

	return task, nil
}

func (tc *TaskController) DeleteTask(taskId string) error {
	_, err := tc.RetrieveTask(taskId)
	if err != nil {
		return err
	}

	return tc.storeRepo.DeleteTask(taskId)
}

type TaskChange struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

func (tc *TaskController) UpdateTask(taskId string, changes TaskChange) error {
	task, err := tc.RetrieveTask(taskId)
	if err != nil {
		return err
	}

	if changes.Title != "" {
		task.Title = changes.Title
	}

	if changes.Description != "" {
		task.Description = changes.Description
	}

	return tc.storeRepo.UpdateTask(task)
}
