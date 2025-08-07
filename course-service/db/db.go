package db

import (
	"log"

	"github.com/anfastk/E-Learning-microservices-gRPC/course-service/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Init() {
	dsn := "host=localhost user=postgres password=131020 dbname=elearn_course port=5432 sslmode=disable"
	var err error
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("DB connection failed: ", err)
	}
	DB.AutoMigrate(&models.Admin{}, &models.Course{})
}
