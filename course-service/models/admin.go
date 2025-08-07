package models

type Admin struct {
	ID       string `gorm:"primaryKey"`
	Email    string `gorm:"unique"`
	Password string
}
