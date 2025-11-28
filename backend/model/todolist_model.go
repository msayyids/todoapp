package model

import "time"

type TodoRequest struct {
	Title       string     `json:"title" binding:"required"`
	Description string     `json:"description"`
	Completed   bool       `json:"completed"`
	CategoryId  int        `json:"categoryId" binding:"required"`
	Priority    string     `json:"priority" binding:"required"`
	DueDate     *time.Time `json:"dueDate" binding:"required"`
}

type Todo struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Completed   bool      `json:"completed"`
	CategoryID  uint      `json:"-"`
	Category    Category  `gorm:"foreignKey:CategoryID" json:"category"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type TodosParams struct {
	Page      int
	Limit     int
	Search    string
	SortBy    string
	SortOrder string //asc / desc
}
