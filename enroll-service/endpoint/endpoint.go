package endpoint

import (
	"context"

	"github.com/anfastk/E-Learning-microservices-gRPC/enroll-service/service"
	"github.com/go-kit/kit/endpoint"
)

type Endpoints struct {
	EnrollCourseEndpoint    endpoint.Endpoint
	ListEnrollmentsEndpoint endpoint.Endpoint
}

func MakeEndpoints(s service.EnrollService) Endpoints {
	return Endpoints{
		EnrollCourseEndpoint:    makeEnrollCourseEndpoint(s),
		ListEnrollmentsEndpoint: makeListEnrollmentsEndpoint(s),
	}
}

// EnrollCourse Endpoint

type EnrollCourseRequest struct {
	UserID   string `json:"user_id"`
	CourseID string `json:"course_id"`
}

type EnrollCourseResponse struct {
	Success      bool   `json:"success"`
	Message      string `json:"message"`
	EnrollmentID string `json:"enrollment_id"`
}

func makeEnrollCourseEndpoint(s service.EnrollService) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(EnrollCourseRequest)
		success, msg, id := s.EnrollCourse(ctx, req.UserID, req.CourseID)
		return EnrollCourseResponse{Success: success, Message: msg, EnrollmentID: id}, nil
	}
}

// ListEnrollments Endpoint

type ListEnrollmentsRequest struct {
	UserID string `json:"user_id"`
}

type Enrollment struct {
	ID       string `json:"id"`
	UserID   string `json:"user_id"`
	CourseID string `json:"course_id"`
}

type ListEnrollmentsResponse struct {
	Enrollments []Enrollment `json:"enrollments"`
}

func makeListEnrollmentsEndpoint(s service.EnrollService) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(ListEnrollmentsRequest)
		enrollments, err := s.ListEnrollments(ctx, req.UserID)
		if err != nil {
			return ListEnrollmentsResponse{Enrollments: []Enrollment{}}, nil
		}

		var res []Enrollment
		for _, e := range enrollments {
			res = append(res, Enrollment{
				ID:       e.ID,
				UserID:   e.UserID,
				CourseID: e.CourseID,
			})
		}
		return ListEnrollmentsResponse{Enrollments: res}, nil
	}
}
