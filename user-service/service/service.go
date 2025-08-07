package service

import (
	"context"

	"github.com/anfastk/E-Learning-microservices-gRPC/user-service/db"
	"github.com/anfastk/E-Learning-microservices-gRPC/user-service/models"
	"github.com/anfastk/E-Learning-microservices-gRPC/user-service/utils"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type UserService interface {
	Signup(ctx context.Context, name, email, password string) (bool, string)
	Login(ctx context.Context, email, password string) (string, string)
}

type userService struct{}

func NewUserService() UserService {
	return &userService{}
}

func (s *userService) Signup(ctx context.Context, name, email, password string) (bool, string) {
	hashedPwd, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	user := models.User{
		ID:       uuid.New().String(),
		Name:     name,
		Email:    email,
		Password: string(hashedPwd),
	}
	err := db.DB.Create(&user).Error
	if err != nil {
		return false, "Signup failed"
	}
	return true, "Signup success"
}

func (s *userService) Login(ctx context.Context, email, password string) (string, string) {
	var user models.User
	err := db.DB.Where("email = ?", email).First(&user).Error
	if err != nil {
		return "", "User not found"
	}
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return "", "Invalid password"
	}
	token, _ := utils.GenerateJWT(user.ID)
	return token, "Login success"
}
