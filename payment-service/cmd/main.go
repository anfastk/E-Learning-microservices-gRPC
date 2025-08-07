package main

import (
	"fmt"
	"log"
	"net"
	"net/http"

	"github.com/anfastk/E-Learning-microservices-gRPC/payment-service/db"
	"github.com/anfastk/E-Learning-microservices-gRPC/payment-service/endpoint"
	paymentpb "github.com/anfastk/E-Learning-microservices-gRPC/proto/payment"
	"github.com/anfastk/E-Learning-microservices-gRPC/payment-service/service"
	"github.com/anfastk/E-Learning-microservices-gRPC/payment-service/transport"
	"google.golang.org/grpc"
)

func main() {
	fmt.Println("Starting payment-service...")

	db.Init()

	service.InitEnrollClient() 

	svc := service.NewPaymentService()

	ep := endpoint.MakeEndpoints(svc)

	go func() {
		fmt.Println("HTTP server listening on :8084")
		handler := transport.NewHTTPHandler(ep)
		log.Fatal(http.ListenAndServe(":8084", handler))
	}()

	grpcServer := grpc.NewServer()
	paymentpb.RegisterPaymentServiceServer(grpcServer, transport.NewGRPCServer(ep))

	lis, err := net.Listen("tcp", ":50054")
	if err != nil {
		log.Fatal("gRPC Listen error:", err)
	}

	fmt.Println("gRPC server listening on :50054")
	log.Fatal(grpcServer.Serve(lis))
}
