package transport

import (
	"context"
	coursepb "github.com/anfastk/E-Learning-microservices-gRPC/course-service/proto"
	"github.com/anfastk/E-Learning-microservices-gRPC/course-service/endpoint"
	"github.com/go-kit/kit/transport/grpc"
)

type grpcServer struct {
	adminLogin   grpc.Handler
	addCourse    grpc.Handler
	updateCourse grpc.Handler
	deleteCourse grpc.Handler
	listCourses  grpc.Handler

	coursepb.UnimplementedCourseServiceServer
}

func NewGRPCServer(endpoints endpoint.Endpoints) coursepb.CourseServiceServer {
	return &grpcServer{
		adminLogin: grpc.NewServer(
			endpoints.AdminLoginEndpoint,
			decodeAdminLoginRequest,
			encodeAdminLoginResponse,
		),
		addCourse: grpc.NewServer(
			endpoints.AddCourseEndpoint,
			decodeAddCourseRequest,
			encodeAddCourseResponse,
		),
		updateCourse: grpc.NewServer(
			endpoints.UpdateCourseEndpoint,
			decodeUpdateCourseRequest,
			encodeUpdateCourseResponse,
		),
		deleteCourse: grpc.NewServer(
			endpoints.DeleteCourseEndpoint,
			decodeDeleteCourseRequest,
			encodeDeleteCourseResponse,
		),
		listCourses: grpc.NewServer(
			endpoints.ListCoursesEndpoint,
			decodeListCoursesRequest,
			encodeListCoursesResponse,
		),
	}
}

// ===== AdminLogin =====
func (s *grpcServer) AdminLogin(ctx context.Context, req *coursepb.AdminLoginRequest) (*coursepb.AdminLoginResponse, error) {
	_, resp, err := s.adminLogin.ServeGRPC(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp.(*coursepb.AdminLoginResponse), nil
}

func decodeAdminLoginRequest(_ context.Context, request interface{}) (interface{}, error) {
	req := request.(*coursepb.AdminLoginRequest)
	return endpoint.AdminLoginRequest{Email: req.Email, Password: req.Password}, nil
}

func encodeAdminLoginResponse(_ context.Context, response interface{}) (interface{}, error) {
	resp := response.(endpoint.AdminLoginResponse)
	return &coursepb.AdminLoginResponse{Token: resp.Token, Message: resp.Message}, nil
}

// ===== AddCourse =====
func (s *grpcServer) AddCourse(ctx context.Context, req *coursepb.AddCourseRequest) (*coursepb.AddCourseResponse, error) {
	_, resp, err := s.addCourse.ServeGRPC(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp.(*coursepb.AddCourseResponse), nil
}

func decodeAddCourseRequest(_ context.Context, request interface{}) (interface{}, error) {
	req := request.(*coursepb.AddCourseRequest)
	return endpoint.AddCourseRequest{Title: req.Title, Description: req.Description}, nil
}

func encodeAddCourseResponse(_ context.Context, response interface{}) (interface{}, error) {
	resp := response.(endpoint.AddCourseResponse)
	return &coursepb.AddCourseResponse{Success: resp.Success, Message: resp.Message, CourseId: resp.CourseId}, nil
}

// ===== UpdateCourse =====
func (s *grpcServer) UpdateCourse(ctx context.Context, req *coursepb.UpdateCourseRequest) (*coursepb.UpdateCourseResponse, error) {
	_, resp, err := s.updateCourse.ServeGRPC(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp.(*coursepb.UpdateCourseResponse), nil
}

func decodeUpdateCourseRequest(_ context.Context, request interface{}) (interface{}, error) {
	req := request.(*coursepb.UpdateCourseRequest)
	return endpoint.UpdateCourseRequest{CourseId: req.CourseId, Title: req.Title, Description: req.Description}, nil
}

func encodeUpdateCourseResponse(_ context.Context, response interface{}) (interface{}, error) {
	resp := response.(endpoint.UpdateCourseResponse)
	return &coursepb.UpdateCourseResponse{Success: resp.Success, Message: resp.Message}, nil
}

// ===== DeleteCourse =====
func (s *grpcServer) DeleteCourse(ctx context.Context, req *coursepb.DeleteCourseRequest) (*coursepb.DeleteCourseResponse, error) {
	_, resp, err := s.deleteCourse.ServeGRPC(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp.(*coursepb.DeleteCourseResponse), nil
}

func decodeDeleteCourseRequest(_ context.Context, request interface{}) (interface{}, error) {
	req := request.(*coursepb.DeleteCourseRequest)
	return endpoint.DeleteCourseRequest{CourseId: req.CourseId}, nil
}

func encodeDeleteCourseResponse(_ context.Context, response interface{}) (interface{}, error) {
	resp := response.(endpoint.DeleteCourseResponse)
	return &coursepb.DeleteCourseResponse{Success: resp.Success, Message: resp.Message}, nil
}

// ===== ListCourses =====
func (s *grpcServer) ListCourses(ctx context.Context, req *coursepb.ListCoursesRequest) (*coursepb.ListCoursesResponse, error) {
	_, resp, err := s.listCourses.ServeGRPC(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp.(*coursepb.ListCoursesResponse), nil
}

func decodeListCoursesRequest(_ context.Context, request interface{}) (interface{}, error) {
	return endpoint.ListCoursesRequest{}, nil
}

func encodeListCoursesResponse(_ context.Context, response interface{}) (interface{}, error) {
	resp := response.(endpoint.ListCoursesResponse)
	courses := make([]*coursepb.Course, len(resp.Courses))
	for i, c := range resp.Courses {
		courses[i] = &coursepb.Course{
			Id:          c.ID,
			Title:       c.Title,
			Description: c.Description,
		}
	}
	return &coursepb.ListCoursesResponse{Courses: courses}, nil
}
