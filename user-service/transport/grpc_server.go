package transport

import (
	"context"

	"github.com/anfastk/E-Learning-microservices-gRPC/user-service/endpoint"
	userpb "github.com/anfastk/E-Learning-microservices-gRPC/proto/user"
	"github.com/go-kit/kit/transport/grpc"
)

type grpcServer struct {
	signup grpc.Handler
	login  grpc.Handler
	userpb.UnimplementedUserServiceServer
}

func NewGRPCServer(endpoints endpoint.Endpoints) userpb.UserServiceServer {
	return &grpcServer{
		signup: grpc.NewServer(
			endpoints.SignupEndpoint,
			decodeSignupRequest,
			encodeSignupResponse,
		),
		login: grpc.NewServer(
			endpoints.LoginEndpoint,
			decodeLoginRequest,
			encodeLoginResponse,
		),
	}
}

// ==== Signup ====

func (s *grpcServer) Signup(ctx context.Context, req *userpb.SignupRequest) (*userpb.SignupResponse, error) {
	_, resp, err := s.signup.ServeGRPC(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp.(*userpb.SignupResponse), nil
}

func decodeSignupRequest(_ context.Context, req interface{}) (interface{}, error) {
	r := req.(*userpb.SignupRequest)
	return endpoint.SignupRequest{
		Name:     r.Name,
		Email:    r.Email,
		Password: r.Password,
	}, nil
}

func encodeSignupResponse(_ context.Context, resp interface{}) (interface{}, error) {
	r := resp.(endpoint.SignupResponse)
	return &userpb.SignupResponse{
		Success: r.Success,
		Message: r.Message,
	}, nil
}

// ==== Login ====

func (s *grpcServer) Login(ctx context.Context, req *userpb.LoginRequest) (*userpb.LoginResponse, error) {
	_, resp, err := s.login.ServeGRPC(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp.(*userpb.LoginResponse), nil
}

func decodeLoginRequest(_ context.Context, req interface{}) (interface{}, error) {
	r := req.(*userpb.LoginRequest)
	return endpoint.LoginRequest{
		Email:    r.Email,
		Password: r.Password,
	}, nil
}

func encodeLoginResponse(_ context.Context, resp interface{}) (interface{}, error) {
	r := resp.(endpoint.LoginResponse)
	return &userpb.LoginResponse{
		Token:   r.Token,
		Message: r.Message,
	}, nil
}
