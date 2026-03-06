package task

import (
	"gorm.io/gorm"
)

type RepositoryInterface interface {
	CreateTask(postTask *Task) error
	GetAllTasks() ([]Task, error)
	GetTaskByID(id uint) (Task, error)
	GetTasksByUserID(userID uint) ([]Task, error)
	UpdateTask(postTask Task) error
	DeleteTask(id uint) error
}

type structRepository struct {
	db *gorm.DB
}

func NewTaskRepository(db *gorm.DB) RepositoryInterface {
	return &structRepository{db: db}
}

func (r *structRepository) GetAllTasks() ([]Task, error) {
	var tasks []Task

	err := r.db.Find(&tasks).Error
	return tasks, err
}

func (r *structRepository) GetTaskByID(id uint) (Task, error) {
	var postTask Task
	err := r.db.First(&postTask, "id = ?", id).Error
	return postTask, err
}

func (r *structRepository) GetTasksByUserID(userID uint) ([]Task, error) {
	var tasks []Task

	result := r.db.Where("user_id = ?", userID).Find(&tasks)

	if result.Error != nil {
		return nil, result.Error
	}

	return tasks, nil
}

func (r *structRepository) CreateTask(postTask *Task) error {
	return r.db.Create(&postTask).Error
}

func (r *structRepository) UpdateTask(postTask Task) error {
	return r.db.Save(&postTask).Error
}

func (r *structRepository) DeleteTask(id uint) error {
	return r.db.Delete(&Task{}, "id = ?", id).Error
}
