package transport

import (
	"context"
	"github.com/anfastk/E-Learning-microservices-gRPC/enroll-service/endpoint"
	enrollpb "github.com/anfastk/E-Learning-microservices-gRPC/enroll-service/proto"
	"github.com/go-kit/kit/transport/grpc"
)

type grpcServer struct {
	enrollCourse    grpc.Handler
	listEnrollments grpc.Handler

	enrollpb.UnimplementedEnrollServiceServer
}

func NewGRPCServer(endpoints endpoint.Endpoints) enrollpb.EnrollServiceServer {
	return &grpcServer{
		enrollCourse: grpc.NewServer(
			endpoints.EnrollCourseEndpoint,
			decodeEnrollCourseRequest,
			encodeEnrollCourseResponse,
		),
		listEnrollments: grpc.NewServer(
			endpoints.ListEnrollmentsEndpoint,
			decodeListEnrollmentsRequest,
			encodeListEnrollmentsResponse,
		),
	}
}

// EnrollCourse
func (s *grpcServer) EnrollCourse(ctx context.Context, req *enrollpb.EnrollCourseRequest) (*enrollpb.EnrollCourseResponse, error) {
	_, resp, err := s.enrollCourse.ServeGRPC(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp.(*enrollpb.EnrollCourseResponse), nil
}

func decodeEnrollCourseRequest(_ context.Context, request interface{}) (interface{}, error) {
	req := request.(*enrollpb.EnrollCourseRequest)
	return endpoint.EnrollCourseRequest{UserID: req.UserId, CourseID: req.CourseId}, nil
}

func encodeEnrollCourseResponse(_ context.Context, response interface{}) (interface{}, error) {
	resp := response.(endpoint.EnrollCourseResponse)
	return &enrollpb.EnrollCourseResponse{Success: resp.Success, Message: resp.Message, EnrollmentId: resp.EnrollmentID}, nil
}

// ListEnrollments
func (s *grpcServer) ListEnrollments(ctx context.Context, req *enrollpb.ListEnrollmentsRequest) (*enrollpb.ListEnrollmentsResponse, error) {
	_, resp, err := s.listEnrollments.ServeGRPC(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp.(*enrollpb.ListEnrollmentsResponse), nil
}

func decodeListEnrollmentsRequest(_ context.Context, request interface{}) (interface{}, error) {
	req := request.(*enrollpb.ListEnrollmentsRequest)
	return endpoint.ListEnrollmentsRequest{UserID: req.UserId}, nil
}

func encodeListEnrollmentsResponse(_ context.Context, response interface{}) (interface{}, error) {
	resp := response.(endpoint.ListEnrollmentsResponse)
	enrollments := make([]*enrollpb.Enrollment, len(resp.Enrollments))
	for i, e := range resp.Enrollments {
		enrollments[i] = &enrollpb.Enrollment{
			Id:       e.ID,
			UserId:   e.UserID,
			CourseId: e.CourseID,
		}
	}
	return &enrollpb.ListEnrollmentsResponse{Enrollments: enrollments}, nil
}
