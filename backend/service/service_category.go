package service

import (
	"errors"
	"todoapp/entity"
	"todoapp/model"
	"todoapp/repository"

	"github.com/go-playground/validator/v10"
	"gorm.io/gorm"
)

type CategoryService struct {
	Db       *gorm.DB
	validate *validator.Validate
	Cr       *repository.CategoryRepository
}

func NewCategoryService(db *gorm.DB, validate *validator.Validate, cr *repository.CategoryRepository) *CategoryService {
	return &CategoryService{
		Db:       db,
		validate: validate,
		Cr:       cr,
	}
}

func (cs *CategoryService) CreateCategory(category *entity.Category) error {
	if err := cs.validate.Struct(category); err != nil {
		return err
	}

	tx := cs.Db.Begin()

	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			panic(r)
		}
	}()

	if err := cs.Cr.CreateCategory(tx, category); err != nil {
		tx.Rollback()
		return err
	}

	if err := tx.Commit().Error; err != nil {
		return err
	}

	return nil
}

func (cs *CategoryService) UpdateCategory(category *model.Category, id int) error {
	if err := cs.validate.Struct(category); err != nil {
		return err
	}

	if id == 0 {
		return errors.New("category ID is required for update operation")
	}

	tx := cs.Db.Begin()

	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			panic(r)
		}
	}()

	if err := cs.Cr.UpdateCategory(tx, category, id); err != nil {
		tx.Rollback()
		return err
	}

	if err := tx.Commit().Error; err != nil {
		return err
	}

	return nil
}

func (cs *CategoryService) DeleteCategory(categoryId int) error {

	if categoryId == 0 {
		return errors.New("category ID cannot be zero for delete operation")
	}

	tx := cs.Db.Begin()

	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			panic(r)
		}
	}()

	if err := cs.Cr.DeleteCategory(tx, categoryId); err != nil {
		tx.Rollback()
		return err
	}

	if err := tx.Commit().Error; err != nil {
		return err
	}

	return nil
}

func (cs *CategoryService) GetAllCategory() (*[]entity.Category, error) {

	category, err := cs.Cr.GetAllCategories(cs.Db)

	if err != nil {

		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("category not found")
		}
		// Kembalikan error lain
		return nil, err
	}

	// 3. Kembalikan kategori yang ditemukan
	return &category, nil
}

func (cs *CategoryService) GetCategoryById(categoryId int) (*entity.Category, error) {
	if categoryId == 0 {
		return nil, errors.New("category ID cannot be zero for get operation")
	}

	category, err := cs.Cr.GetCategoryById(cs.Db, categoryId)

	if err != nil {
		return nil, err
	}

	return category, nil
}
