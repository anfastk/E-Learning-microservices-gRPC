package service

import (
	"context"

	"github.com/anfastk/E-Learning-microservices-gRPC/course-service/db"
	"github.com/anfastk/E-Learning-microservices-gRPC/course-service/models"
	"github.com/anfastk/E-Learning-microservices-gRPC/course-service/utils"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type CourseService interface {
	AdminLogin(ctx context.Context, email, password string) (string, string)
	AddCourse(ctx context.Context, title, description string) (bool, string, string)
	UpdateCourse(ctx context.Context, id, title, description string) (bool, string)
	DeleteCourse(ctx context.Context, id string) (bool, string)
	ListCourses(ctx context.Context) ([]models.Course, error)
}

type courseService struct{}

func NewCourseService() CourseService {
	return &courseService{}
}

// ===== Admin Login =====
func (s *courseService) AdminLogin(ctx context.Context, email, password string) (string, string) {
	var admin models.Admin
	err := db.DB.Where("email = ?", email).First(&admin).Error
	if err != nil {
		return "", "Admin not found"
	}
	err = bcrypt.CompareHashAndPassword([]byte(admin.Password), []byte(password))
	if err != nil {
		return "", "Invalid password"
	}
	token, _ := utils.GenerateJWT(admin.ID)
	return token, "Login successful"
}

// ===== Add Course =====
func (s *courseService) AddCourse(ctx context.Context, title, description string) (bool, string, string) {
	course := models.Course{
		ID:          uuid.New().String(),
		Title:       title,
		Description: description,
	}
	err := db.DB.Create(&course).Error
	if err != nil {
		return false, "Failed to add course", ""
	}
	return true, "Course added", course.ID
}

// ===== Update Course =====
func (s *courseService) UpdateCourse(ctx context.Context, id, title, description string) (bool, string) {
	var course models.Course
	err := db.DB.First(&course, "id = ?", id).Error
	if err != nil {
		return false, "Course not found"
	}
	course.Title = title
	course.Description = description
	db.DB.Save(&course)
	return true, "Course updated"
}

// ===== Delete Course =====
func (s *courseService) DeleteCourse(ctx context.Context, id string) (bool, string) {
	err := db.DB.Delete(&models.Course{}, "id = ?", id).Error
	if err != nil {
		return false, "Failed to delete course"
	}
	return true, "Course deleted"
}

// ===== List Courses =====
func (s *courseService) ListCourses(ctx context.Context) ([]models.Course, error) {
	var courses []models.Course
	err := db.DB.Find(&courses).Error
	return courses, err
}
