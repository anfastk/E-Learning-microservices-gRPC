package service

import (
	"context"

	"github.com/anfastk/E-Learning-microservices-gRPC/enroll-service/db"
	"github.com/anfastk/E-Learning-microservices-gRPC/enroll-service/models"
	"github.com/google/uuid"
)

type EnrollService interface {
	EnrollCourse(ctx context.Context, userID, courseID string) (bool, string, string)
	ListEnrollments(ctx context.Context, userID string) ([]models.Enrollment, error)
}

type enrollService struct{}

func NewEnrollService() EnrollService {
	return &enrollService{}
}

func (s *enrollService) EnrollCourse(ctx context.Context, userID, courseID string) (bool, string, string) {
	enrollment := models.Enrollment{
		ID:       uuid.New().String(),
		UserID:   userID,
		CourseID: courseID,
	}
	err := db.DB.Create(&enrollment).Error
	if err != nil {
		return false, "Enrollment failed", ""
	}
	return true, "Enrolled successfully", enrollment.ID
}

func (s *enrollService) ListEnrollments(ctx context.Context, userID string) ([]models.Enrollment, error) {
	var enrollments []models.Enrollment
	err := db.DB.Where("user_id = ?", userID).Find(&enrollments).Error
	return enrollments, err
}
