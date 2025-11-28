package repository

import (
	"todoapp/entity" // Pastikan path ini benar
	"todoapp/model"

	"gorm.io/gorm"
)

type CategoryRepository struct {
}

func NewCategoryRepository() *CategoryRepository {
	return &CategoryRepository{}
}

func (cr *CategoryRepository) CreateCategory(Db *gorm.DB, newCategory *entity.Category) error {
	return Db.Create(newCategory).Error
}

func (cr *CategoryRepository) GetAllCategories(Db *gorm.DB) ([]entity.Category, error) {
	var categories []entity.Category
	result := Db.Find(&categories)
	return categories, result.Error
}

func (cr *CategoryRepository) UpdateCategory(Db *gorm.DB, categoryRequest *model.Category, id int) error {
	editedCategory := entity.Category{
		Name:  categoryRequest.Name,
		Color: categoryRequest.Color,
	}
	return Db.Where("id = ?", id).Updates(editedCategory).Error

}

func (cr *CategoryRepository) DeleteCategory(Db *gorm.DB, categoryId int) error {
	return Db.Delete(&entity.Category{}, categoryId).Error

}

func (cr *CategoryRepository) GetCategoryById(Db *gorm.DB, id int) (*entity.Category, error) {
	category := &entity.Category{}

	result := Db.First(category, id)

	return category, result.Error
}
