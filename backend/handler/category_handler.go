package handler

import (
	"net/http"
	"strconv"
	"todoapp/entity"
	"todoapp/model"
	"todoapp/service"
	"todoapp/utils"

	"github.com/julienschmidt/httprouter"
)

type CategoryHandler struct {
	Cs *service.CategoryService
}

func NewCategoryHandler(cs *service.CategoryService) *CategoryHandler {
	return &CategoryHandler{
		Cs: cs,
	}
}

func (ch *CategoryHandler) GetAllCategories(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
	allcategory, err := ch.Cs.GetAllCategory()
	if err != nil {
		utils.ResponseBody(
			w, model.Response[entity.Todo]{
				Message: "failed to get category",
			}, http.StatusInternalServerError,
		)
		return
	}

	response := model.Response[*[]entity.Category]{
		Message: "success",
		Data:    allcategory,
	}

	utils.ResponseBody(w, response, http.StatusOK)

}

func (ch *CategoryHandler) GetCategoryById(w http.ResponseWriter, r *http.Request, params httprouter.Params) {

	id := params.ByName("id")

	intInd, _ := strconv.Atoi(id)

	category, err := ch.Cs.GetCategoryById(intInd)
	if err != nil {
		utils.ResponseBody(
			w, model.Response[entity.Todo]{
				Message: "failed to get category",
			}, http.StatusInternalServerError,
		)
		return
	}

	response := model.Response[*entity.Category]{
		Message: "success",
		Data:    category,
	}

	utils.ResponseBody(w, response, http.StatusOK)

}
