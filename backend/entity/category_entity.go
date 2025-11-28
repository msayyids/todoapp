package entity

import "time"

type Category struct {
	Id        int       `gorm:"column:id;primaryKey"`
	Name      string    `gorm:"column:name"`
	Color     string    `gorm:"column:color"`
	CreatedAt time.Time `gorm:"column:created_at"`
}
