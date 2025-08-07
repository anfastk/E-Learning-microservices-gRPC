package endpoint

import (
	"context"

	"github.com/anfastk/E-Learning-microservices-gRPC/course-service/service"
	"github.com/go-kit/kit/endpoint"
)

type Endpoints struct {
	AdminLoginEndpoint  endpoint.Endpoint
	AddCourseEndpoint   endpoint.Endpoint
	UpdateCourseEndpoint endpoint.Endpoint
	DeleteCourseEndpoint endpoint.Endpoint
	ListCoursesEndpoint  endpoint.Endpoint
}

func MakeEndpoints(s service.CourseService) Endpoints {
	return Endpoints{
		AdminLoginEndpoint:  makeAdminLoginEndpoint(s),
		AddCourseEndpoint:   makeAddCourseEndpoint(s),
		UpdateCourseEndpoint: makeUpdateCourseEndpoint(s),
		DeleteCourseEndpoint: makeDeleteCourseEndpoint(s),
		ListCoursesEndpoint:  makeListCoursesEndpoint(s),
	}
}

// ===== Admin Login =====

type AdminLoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type AdminLoginResponse struct {
	Token   string `json:"token"`
	Message string `json:"message"`
}

func makeAdminLoginEndpoint(s service.CourseService) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(AdminLoginRequest)
		token, msg := s.AdminLogin(ctx, req.Email, req.Password)
		return AdminLoginResponse{Token: token, Message: msg}, nil
	}
}

// ===== Add Course =====

type AddCourseRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

type AddCourseResponse struct {
	Success  bool   `json:"success"`
	Message  string `json:"message"`
	CourseId string `json:"course_id"`
}

func makeAddCourseEndpoint(s service.CourseService) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(AddCourseRequest)
		success, msg, id := s.AddCourse(ctx, req.Title, req.Description)
		return AddCourseResponse{Success: success, Message: msg, CourseId: id}, nil
	}
}

// ===== Update Course =====

type UpdateCourseRequest struct {
	CourseId    string `json:"course_id"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

type UpdateCourseResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

func makeUpdateCourseEndpoint(s service.CourseService) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(UpdateCourseRequest)
		success, msg := s.UpdateCourse(ctx, req.CourseId, req.Title, req.Description)
		return UpdateCourseResponse{Success: success, Message: msg}, nil
	}
}

// ===== Delete Course =====

type DeleteCourseRequest struct {
	CourseId string `json:"course_id"`
}

type DeleteCourseResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

func makeDeleteCourseEndpoint(s service.CourseService) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(DeleteCourseRequest)
		success, msg := s.DeleteCourse(ctx, req.CourseId)
		return DeleteCourseResponse{Success: success, Message: msg}, nil
	}
}

// ===== List Courses =====

type ListCoursesRequest struct{}

type ListCoursesResponse struct {
	Courses []struct {
		ID          string `json:"id"`
		Title       string `json:"title"`
		Description string `json:"description"`
	} `json:"courses"`
}

func makeListCoursesEndpoint(s service.CourseService) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		courses, err := s.ListCourses(ctx)
		if err != nil {
			return ListCoursesResponse{Courses: []struct {
				ID          string `json:"id"`
				Title       string `json:"title"`
				Description string `json:"description"`
			}{}}, nil
		}
		// map models.Course to response struct
		resCourses := make([]struct {
			ID          string `json:"id"`
			Title       string `json:"title"`
			Description string `json:"description"`
		}, len(courses))

		for i, c := range courses {
			resCourses[i].ID = c.ID
			resCourses[i].Title = c.Title
			resCourses[i].Description = c.Description
		}

		return ListCoursesResponse{Courses: resCourses}, nil
	}
}
