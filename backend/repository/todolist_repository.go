package repository

import (
	"errors"
	"fmt"
	"todoapp/entity"
	"todoapp/model"

	"gorm.io/gorm"
)

type TodoListRepository struct {
}

func NewTodoListRepository() *TodoListRepository {
	return &TodoListRepository{}
}

func (tr *TodoListRepository) CreateTodo(Db *gorm.DB, newTodo *entity.Todo) error {

	return Db.Create(newTodo).Error

}

func (tr *TodoListRepository) UpdateTodo(Db *gorm.DB, updateTodoReq *model.TodoRequest, id int) error {

	editedTodo := entity.Todo{
		Title:       updateTodoReq.Title,
		Description: updateTodoReq.Description,
		Completed:   updateTodoReq.Completed,
		CategoryId:  updateTodoReq.CategoryId,
		Priority:    updateTodoReq.Priority,
		DueDate:     updateTodoReq.DueDate,
	}
	return Db.Where("id = ?", id).Updates(editedTodo).Error

}

func (tr *TodoListRepository) DeleteTodoList(Db *gorm.DB, id int) error {
	var todo entity.Todo
	return Db.Delete(&todo, id).Error
}

func (tr *TodoListRepository) EditTodo(Db *gorm.DB, editTodoReq *model.TodoRequest, id int) error {
	updates := make(map[string]interface{})

	if editTodoReq.Title != "" {
		updates["title"] = editTodoReq.Title
	}
	if editTodoReq.Description != "" {
		updates["description"] = editTodoReq.Description
	}

	if editTodoReq.Completed {
		updates["completed"] = editTodoReq.Completed
	}

	if editTodoReq.Priority != "" {
		updates["priority"] = editTodoReq.Priority
	}
	if editTodoReq.DueDate != nil {
		updates["due_date"] = editTodoReq.DueDate
	}
	if editTodoReq.CategoryId != 0 {
		updates["category_id"] = editTodoReq.CategoryId
	}

	if len(updates) == 0 {
		return errors.New("no fields provided for partial update (PATCH)")
	}

	return Db.Model(&entity.Todo{}).Where("id = ?", id).Updates(updates).Error

}

func (tr *TodoListRepository) GetTodo(Db *gorm.DB, params model.TodosParams) (*[]entity.Todo, int64, error) {
	var todos []entity.Todo
	var totalRecords int64

	query := Db.Model(&entity.Todo{})

	if params.Search != "" {
		searchQuery := fmt.Sprintf("title LIKE '%%%s%%' OR description LIKE '%%%s%%'", params.Search, params.Search)
		query = query.Where(searchQuery)
	}

	if err := query.Count(&totalRecords).Error; err != nil {
		return nil, 0, err
	}

	if params.SortBy != "" && params.SortOrder != "" {
		orderClause := fmt.Sprintf("%s %s", params.SortBy, params.SortOrder)
		query = query.Order(orderClause)
	} else {
		query = query.Order("id asc")
	}

	limit := 10
	if params.Limit > 0 {
		limit = params.Limit
	}
	page := 1
	if params.Page > 0 {
		page = params.Page
	}

	offset := (page - 1) * limit

	query = query.Limit(limit).Offset(offset)

	result := query.Find(&todos)

	return &todos, totalRecords, result.Error
}

func (tr *TodoListRepository) GetTodoById(db *gorm.DB, id int) (*entity.Todo, error) {

	if id == 0 {
		return nil, errors.New("todo ID cannot be zero")
	}

	var todo entity.Todo

	err := db.Preload("Category").First(&todo, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}

		return nil, fmt.Errorf("database error retrieving todo: %w", err)
	}

	return &todo, nil
}
