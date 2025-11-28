package service

import (
	"math"
	"todoapp/entity"
	"todoapp/model"
	"todoapp/repository"

	"github.com/go-playground/validator/v10"
	"gorm.io/gorm"
)

type TodoListService struct {
	Db       *gorm.DB
	validate *validator.Validate
	Tr       *repository.TodoListRepository
}

func NewTodoListService(db *gorm.DB, validate *validator.Validate, tr *repository.TodoListRepository) *TodoListService {
	return &TodoListService{
		Db:       db,
		validate: validate,
		Tr:       tr,
	}
}

func (ts *TodoListService) CreateTodoList(todoReq *model.TodoRequest) error {

	if err := ts.validate.Struct(todoReq); err != nil {
		return err
	}

	tx := ts.Db.Begin()

	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			panic(r)
		}
	}()

	newlist := entity.Todo{
		Title:       todoReq.Title,
		Description: todoReq.Description,
		Completed:   todoReq.Completed,
		CategoryId:  todoReq.CategoryId,
		Priority:    todoReq.Priority,
		DueDate:     todoReq.DueDate,
	}

	if err := ts.Tr.CreateTodo(tx, &newlist); err != nil {
		tx.Rollback()
		return err
	}

	if err := tx.Commit().Error; err != nil {
		return err
	}

	return nil
}

func (ts *TodoListService) GetAllTodos(params model.TodosParams) (*[]entity.Todo, int64, int, error) {
	allTodos, total, err := ts.Tr.GetTodo(ts.Db, params)
	if err != nil {
		return nil, 0, 0, err
	}

	totalPage := 0
	limit := params.Limit

	if total > 0 && limit > 0 {
		totalPage = int(math.Ceil(float64(total) / float64(limit)))
	}

	return allTodos, total, totalPage, nil
}

func (ts *TodoListService) GetTodoById(id int) (*entity.Todo, error) {
	tx := ts.Db.Begin()

	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			panic(r)
		}
	}()

	todos, err := ts.Tr.GetTodoById(tx, id)
	if err != nil {
		tx.Rollback()
		return nil, err
	}

	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	return todos, nil
}

func (ts *TodoListService) DeleteTodoList(id int) error {
	tx := ts.Db.Begin()

	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			panic(r)
		}
	}()

	if err := ts.Tr.DeleteTodoList(tx, id); err != nil {
		tx.Rollback()
		return err
	}

	if err := tx.Commit().Error; err != nil {
		return err
	}

	return nil
}

func (ts *TodoListService) UpdateTodoList(todoReq *model.TodoRequest, id int) error {
	if err := ts.validate.Struct(todoReq); err != nil {
		return err
	}

	tx := ts.Db.Begin()

	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			panic(r)
		}
	}()

	if err := ts.Tr.UpdateTodo(tx, todoReq, id); err != nil {
		tx.Rollback()
		return err
	}
	if err := tx.Commit().Error; err != nil {
		return err
	}
	return nil
}
