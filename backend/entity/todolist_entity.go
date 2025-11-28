package entity

import "time"

type Todo struct {
	Id          int        `gorm:"column:id;primaryKey"`
	Title       string     `gorm:"column:title"`
	Description string     `gorm:"column:description"`
	Completed   bool       `gorm:"column:completed"`
	CategoryId  int        `gorm:"column:category_id"`
	Category    Category   `gorm:"foreignKey:CategoryId"`
	Priority    string     `gorm:"column:priority"`
	DueDate     *time.Time `gorm:"column:due_date"`
	CreatedAt   time.Time  `gorm:"column:created_at"`
	UpdatedAt   time.Time  `gorm:"column:updated_at"`
}
