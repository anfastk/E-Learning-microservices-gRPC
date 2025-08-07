package main

import (
	"fmt"
	"log"
	"net"
	"net/http"

	"github.com/anfastk/E-Learning-microservices-gRPC/enroll-service/db"
	"github.com/anfastk/E-Learning-microservices-gRPC/enroll-service/endpoint"
	enrollpb "github.com/anfastk/E-Learning-microservices-gRPC/enroll-service/proto"
	"github.com/anfastk/E-Learning-microservices-gRPC/enroll-service/service"
	"github.com/anfastk/E-Learning-microservices-gRPC/enroll-service/transport"
	"google.golang.org/grpc"
)

func main() {
	fmt.Println("Starting enroll-service...")

	db.Init()

	svc := service.NewEnrollService()
	ep := endpoint.MakeEndpoints(svc)

	go func() {
		fmt.Println("HTTP server listening on :8083")
		handler := transport.NewHTTPHandler(ep)
		log.Fatal(http.ListenAndServe(":8083", handler))
	}()

	grpcServer := grpc.NewServer()
	enrollpb.RegisterEnrollServiceServer(grpcServer, transport.NewGRPCServer(ep))

	lis, err := net.Listen("tcp", ":50053")
	if err != nil {
		log.Fatal("gRPC Listen error:", err)
	}

	fmt.Println("gRPC server listening on :50053")
	log.Fatal(grpcServer.Serve(lis))
}
