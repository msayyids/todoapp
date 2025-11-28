package router

import (
	"todoapp/config"
	"todoapp/handler"
	"todoapp/repository"
	"todoapp/service"

	"github.com/go-playground/validator/v10"
	"github.com/julienschmidt/httprouter"
)

func InitRoutes() *httprouter.Router {
	router := httprouter.New()

	validate := validator.New()
	db := config.DbConnection()

	todoRepository := repository.NewTodoListRepository()
	todoService := service.NewTodoListService(db, validate, todoRepository)
	todoHandler := handler.NewTodoListHandler(todoService)

	categoryRepository := repository.NewCategoryRepository()
	categoryService := service.NewCategoryService(db, validate, categoryRepository)
	categoryHandler := handler.NewCategoryHandler(categoryService)

	router.POST("/api/todos", todoHandler.CreateNewTodolist)
	router.GET("/api/todos", todoHandler.GetAllTodos)
	router.GET("/api/todos/:id", todoHandler.GetTodoListById)
	router.DELETE("/api/todos/:id", todoHandler.DeleteTodoListById)
	router.PUT("/api/todos/:id", todoHandler.UpdateTodoList)
	router.PATCH("/api/todos/:id", todoHandler.UpdateTodoList)

	router.GET("/api/category", categoryHandler.GetAllCategories)
	router.GET("/api/category/:id", categoryHandler.GetCategoryById)

	return router
}
