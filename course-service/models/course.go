package models

type Course struct {
	ID          string `gorm:"primaryKey"`
	Title       string
	Description string
}
