package main

import (
	"fmt"
	"log"
	"net"
	"net/http"

	"github.com/anfastk/E-Learning-microservices-gRPC/course-service/db"
	"github.com/anfastk/E-Learning-microservices-gRPC/course-service/endpoint"
	coursepb "github.com/anfastk/E-Learning-microservices-gRPC/course-service/proto"
	"github.com/anfastk/E-Learning-microservices-gRPC/course-service/service"
	"github.com/anfastk/E-Learning-microservices-gRPC/course-service/transport"

	"google.golang.org/grpc"
)

func main() {
	fmt.Println("Starting course-service...")

	db.Init()

	svc := service.NewCourseService()
	ep := endpoint.MakeEndpoints(svc)

	// Start HTTP server
	go func() {
		fmt.Println("HTTP server listening on :8082")
		handler := transport.NewHTTPHandler(ep)
		log.Fatal(http.ListenAndServe(":8082", handler))
	}()

	// Start gRPC server
	grpcServer := grpc.NewServer()
	coursepb.RegisterCourseServiceServer(grpcServer, transport.NewGRPCServer(ep))

	lis, err := net.Listen("tcp", ":50052")
	if err != nil {
		log.Fatal("gRPC Listen error:", err)
	}

	fmt.Println("gRPC server listening on :50052")
	log.Fatal(grpcServer.Serve(lis))
}

/* func main() {
	db.Init()
	hashed, _ := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)

	admin := models.Admin{
		ID:       uuid.New().String(),
		Email:    "admin@example.com",
		Password: string(hashed),
	}
	db.DB.Create(&admin)
	fmt.Println("Admin created.")
} */
