package main

import (
	"fmt"
	"log"
	"net"
	"net/http"

	"github.com/anfastk/E-Learning-microservices-gRPC/user-service/db"
	"github.com/anfastk/E-Learning-microservices-gRPC/user-service/endpoint"
	userpb "github.com/anfastk/E-Learning-microservices-gRPC/proto/user"
	"github.com/anfastk/E-Learning-microservices-gRPC/user-service/service"
	"github.com/anfastk/E-Learning-microservices-gRPC/user-service/transport"
	"google.golang.org/grpc"
)

func main() {
	fmt.Println("Starting user-service...")

	db.Init()

	svc := service.NewUserService()
	endpoints := endpoint.MakeEndpoints(svc)

	go func() {
		fmt.Println("HTTP listening on :8081")
		httpHandler := transport.NewHTTPHandler(endpoints)
		log.Fatal(http.ListenAndServe(":8081", httpHandler))
	}()

	grpcServer := grpc.NewServer()
	userpb.RegisterUserServiceServer(grpcServer, transport.NewGRPCServer(endpoints))

	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatal("gRPC Listen error:", err)
	}
	fmt.Println("gRPC listening on :50051")
	log.Fatal(grpcServer.Serve(lis))
}
