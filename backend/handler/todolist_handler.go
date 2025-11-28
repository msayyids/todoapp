package handler

import (
	"fmt"
	"net/http"
	"strconv"
	"todoapp/entity"
	"todoapp/model"
	"todoapp/service"
	"todoapp/utils"

	"github.com/julienschmidt/httprouter"
)

type TodoListHandler struct {
	Ts *service.TodoListService
}

func NewTodoListHandler(ts *service.TodoListService) *TodoListHandler {
	return &TodoListHandler{
		Ts: ts,
	}
}

func (th *TodoListHandler) CreateNewTodolist(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
	newtodo := model.TodoRequest{}

	if err := utils.RequestBody(r, &newtodo); err != nil {
		utils.ResponseBody(
			w, model.Response[string]{
				Message: "Invalid request body or format",
				Data:    err.Error(),
			}, http.StatusBadRequest,
		)
		return
	}

	if err := th.Ts.CreateTodoList(&newtodo); err != nil {
		utils.ResponseBody(
			w, model.Response[*entity.Todo]{
				Message: "failed to create new todolist",
				Data:    nil,
			}, http.StatusInternalServerError,
		)
		return
	}

	utils.ResponseBody(
		w, model.Response[*entity.Todo]{
			Message: "success create new list",
			Data:    nil,
		}, http.StatusCreated,
	)

}

func (th *TodoListHandler) GetAllTodos(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
	param := model.TodosParams{}
	query := r.URL.Query()

	param.Page = 1
	if queryPage := query.Get("page"); queryPage != "" {
		if p, err := strconv.Atoi(queryPage); err == nil && p > 0 {
			param.Page = p
		}
	}

	param.Limit = 10
	if queryLimit := query.Get("limit"); queryLimit != "" {
		if l, err := strconv.Atoi(queryLimit); err == nil && l > 0 {
			param.Limit = l
		}
	}

	param.Search = query.Get("search")
	param.SortBy = query.Get("sort_by")
	param.SortOrder = query.Get("sort_order")

	allTodos, total, totalpage, err := th.Ts.GetAllTodos(param)

	if err != nil {
		utils.ResponseBody(
			w, model.Response[[]entity.Todo]{
				Message: fmt.Sprintf("failed to retrieve todos: %s", err.Error()),
				Data:    nil,
			}, http.StatusInternalServerError,
		)
		return
	}

	response := model.Response[[]entity.Todo]{
		Message: fmt.Sprintf("success retrieve all todos: %d", total),
		Data:    *allTodos,
		Pagination: &model.PaginationInfo{
			CurrentPage: param.Page,
			PerPage:     param.Limit,
			Total:       total,
			TotalPages:  totalpage,
		},
	}

	utils.ResponseBody(
		w, response, http.StatusOK,
	)
}

func (th *TodoListHandler) GetTodoListById(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
	id := params.ByName("id")

	intInd, _ := strconv.Atoi(id)

	todo, err := th.Ts.GetTodoById(intInd)
	if err != nil {
		utils.ResponseBody(
			w, model.Response[entity.Todo]{
				Message: "failed to get todo by id",
			}, http.StatusInternalServerError,
		)
		return
	}

	response := model.Response[entity.Todo]{
		Message: "success",
		Data:    *todo,
	}

	utils.ResponseBody(w, response, http.StatusOK)
}

func (th *TodoListHandler) DeleteTodoListById(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
	id := params.ByName("id")

	intInd, _ := strconv.Atoi(id)

	err := th.Ts.DeleteTodoList(intInd)
	if err != nil {
		utils.ResponseBody(
			w, model.Response[entity.Todo]{
				Message: "failed to get todo by id",
			}, http.StatusInternalServerError,
		)
		return
	}

	utils.ResponseBody(w, nil, http.StatusOK)
}

func (th *TodoListHandler) UpdateTodoList(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
	id := params.ByName("id")
	intInd, _ := strconv.Atoi(id)
	newTodo := model.TodoRequest{}
	if err := utils.RequestBody(r, &newTodo); err != nil {
		utils.ResponseBody(
			w, model.Response[string]{
				Message: "Invalid request body or format",
				Data:    err.Error(),
			}, http.StatusBadRequest,
		)
		return
	}

	if err := th.Ts.UpdateTodoList(&newTodo, intInd); err != nil {
		utils.ResponseBody(
			w, model.Response[*entity.Todo]{
				Message: "failed to create new todolist",
				Data:    nil,
			}, http.StatusInternalServerError,
		)
		return
	}

	response := model.Response[*string]{
		Message: "success update list",
		Data:    nil,
	}

	utils.ResponseBody(w, response, http.StatusOK)
}
