package transport

import (
	"context"

	"github.com/anfastk/E-Learning-microservices-gRPC/course-service/endpoint"
	coursepb "github.com/anfastk/E-Learning-microservices-gRPC/proto/course"

	grpctransport "github.com/go-kit/kit/transport/grpc"
	"google.golang.org/grpc"
)

func NewGRPCClient(conn *grpc.ClientConn) endpoint.Endpoints {
	return endpoint.Endpoints{
		AdminLoginEndpoint: grpctransport.NewClient(
			conn,
			"course.CourseService",
			"AdminLogin",
			encodeAdminLoginRequest,
			decodeAdminLoginResponse,
			coursepb.AdminLoginResponse{},
		).Endpoint(),

		AddCourseEndpoint: grpctransport.NewClient(
			conn,
			"course.CourseService",
			"AddCourse",
			encodeAddCourseRequest,
			decodeAddCourseResponse,
			coursepb.AddCourseResponse{},
		).Endpoint(),

		ListCoursesEndpoint: grpctransport.NewClient(
			conn,
			"course.CourseService",
			"ListCourses",
			encodeListCoursesRequest,
			decodeListCoursesResponse,
			coursepb.ListCoursesResponse{},
		).Endpoint(),
	}
}

func encodeAdminLoginRequest(_ context.Context, request interface{}) (interface{}, error) {
	req := request.(endpoint.AdminLoginRequest)
	return &coursepb.AdminLoginRequest{Email: req.Email, Password: req.Password}, nil
}

func decodeAdminLoginResponse(_ context.Context, response interface{}) (interface{}, error) {
	resp := response.(*coursepb.AdminLoginResponse)
	return endpoint.AdminLoginResponse{Token: resp.Token, Message: resp.Message}, nil
}

func encodeAddCourseRequest(_ context.Context, request interface{}) (interface{}, error) {
	req := request.(endpoint.AddCourseRequest)
	return &coursepb.AddCourseRequest{Title: req.Title, Description: req.Description}, nil
}

func decodeAddCourseResponse(_ context.Context, response interface{}) (interface{}, error) {
	resp := response.(*coursepb.AddCourseResponse)
	return endpoint.AddCourseResponse{Success: resp.Success, Message: resp.Message, CourseId: resp.CourseId}, nil
}

func encodeListCoursesRequest(_ context.Context, request interface{}) (interface{}, error) {
	return &coursepb.ListCoursesRequest{}, nil
}

func decodeListCoursesResponse(_ context.Context, response interface{}) (interface{}, error) {
	resp := response.(*coursepb.ListCoursesResponse)
	courses := make([]struct {
		ID          string `json:"id"`
		Title       string `json:"title"`
		Description string `json:"description"`
	}, len(resp.Courses))
	for i, c := range resp.Courses {
		courses[i].ID = c.Id
		courses[i].Title = c.Title
		courses[i].Description = c.Description
	}
	return endpoint.ListCoursesResponse{Courses: courses}, nil
}
