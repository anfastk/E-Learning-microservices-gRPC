package endpoint

import (
	"context"

	"github.com/anfastk/E-Learning-microservices-gRPC/user-service/service"
	"github.com/go-kit/kit/endpoint"
)

type Endpoints struct {
	SignupEndpoint endpoint.Endpoint
	LoginEndpoint  endpoint.Endpoint
}

func MakeEndpoints(s service.UserService) Endpoints {
	return Endpoints{
		SignupEndpoint: makeSignupEndpoint(s),
		LoginEndpoint:  makeLoginEndpoint(s),
	}
}

// ================= Signup ================

type SignupRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type SignupResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

func makeSignupEndpoint(s service.UserService) endpoint.Endpoint {
	return func(ctx context.Context, req interface{}) (interface{}, error) {
		r := req.(SignupRequest)
		success, msg := s.Signup(ctx, r.Name, r.Email, r.Password)
		return SignupResponse{Success: success, Message: msg}, nil
	}
}

// ================= Login ================

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Token   string `json:"token"`
	Message string `json:"message"`
}

func makeLoginEndpoint(s service.UserService) endpoint.Endpoint {
	return func(ctx context.Context, req interface{}) (interface{}, error) {
		r := req.(LoginRequest)
		token, msg := s.Login(ctx, r.Email, r.Password)
		return LoginResponse{Token: token, Message: msg}, nil
	}
}
