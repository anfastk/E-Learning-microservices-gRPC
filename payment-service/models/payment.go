package models

type Payment struct {
	ID        string `gorm:"primaryKey"`
	UserID    string
	CourseID  string
	PaymentID string
	OrderID   string
	Status    string
	Amount    int64
}
