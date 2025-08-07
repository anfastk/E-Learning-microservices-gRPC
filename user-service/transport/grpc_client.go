package transport

import (
	"context"

	"github.com/anfastk/E-Learning-microservices-gRPC/user-service/endpoint"
	userpb "github.com/anfastk/E-Learning-microservices-gRPC/proto/user"

	grpctransport "github.com/go-kit/kit/transport/grpc"
	"google.golang.org/grpc"
)

func NewGRPCClient(conn *grpc.ClientConn) endpoint.Endpoints {
	return endpoint.Endpoints{
		SignupEndpoint: grpctransport.NewClient(
			conn,
			"user.UserService",
			"Signup",
			encodeSignupGRPCRequest,
			decodeSignupGRPCResponse,
			userpb.SignupResponse{},
		).Endpoint(),

		LoginEndpoint: grpctransport.NewClient(
			conn,
			"user.UserService",
			"Login",
			encodeLoginGRPCRequest,
			decodeLoginGRPCResponse,
			userpb.LoginResponse{},
		).Endpoint(),
	}
}

func encodeSignupGRPCRequest(_ context.Context, req interface{}) (interface{}, error) {
	r := req.(endpoint.SignupRequest)
	return &userpb.SignupRequest{
		Name:     r.Name,
		Email:    r.Email,
		Password: r.Password,
	}, nil
}

func decodeSignupGRPCResponse(_ context.Context, resp interface{}) (interface{}, error) {
	r := resp.(*userpb.SignupResponse)
	return endpoint.SignupResponse{
		Success: r.Success,
		Message: r.Message,
	}, nil
}

func encodeLoginGRPCRequest(_ context.Context, req interface{}) (interface{}, error) {
	r := req.(endpoint.LoginRequest)
	return &userpb.LoginRequest{
		Email:    r.Email,
		Password: r.Password,
	}, nil
}

func decodeLoginGRPCResponse(_ context.Context, resp interface{}) (interface{}, error) {
	r := resp.(*userpb.LoginResponse)
	return endpoint.LoginResponse{
		Token:   r.Token,
		Message: r.Message,
	}, nil
}
