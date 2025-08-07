package transport

import (
	"context"

	"github.com/anfastk/E-Learning-microservices-gRPC/enroll-service/endpoint"
	enrollpb "github.com/anfastk/E-Learning-microservices-gRPC/enroll-service/proto"
	grpctransport "github.com/go-kit/kit/transport/grpc"
	"google.golang.org/grpc"
)

func NewGRPCClient(conn *grpc.ClientConn) endpoint.Endpoints {
	return endpoint.Endpoints{
		EnrollCourseEndpoint: grpctransport.NewClient(
			conn,
			"enroll.EnrollService",
			"EnrollCourse",
			encodeEnrollCourseRequest,
			decodeEnrollCourseResponse,
			enrollpb.EnrollCourseResponse{},
		).Endpoint(),

		ListEnrollmentsEndpoint: grpctransport.NewClient(
			conn,
			"enroll.EnrollService",
			"ListEnrollments",
			encodeListEnrollmentsRequest,
			decodeListEnrollmentsResponse,
			enrollpb.ListEnrollmentsResponse{},
		).Endpoint(),
	}
}

func encodeEnrollCourseRequest(_ context.Context, request interface{}) (interface{}, error) {
	req := request.(endpoint.EnrollCourseRequest)
	return &enrollpb.EnrollCourseRequest{UserId: req.UserID, CourseId: req.CourseID}, nil
}

func decodeEnrollCourseResponse(_ context.Context, response interface{}) (interface{}, error) {
	resp := response.(*enrollpb.EnrollCourseResponse)
	return endpoint.EnrollCourseResponse{Success: resp.Success, Message: resp.Message, EnrollmentID: resp.EnrollmentId}, nil
}

func encodeListEnrollmentsRequest(_ context.Context, request interface{}) (interface{}, error) {
	req := request.(endpoint.ListEnrollmentsRequest)
	return &enrollpb.ListEnrollmentsRequest{UserId: req.UserID}, nil
}

func decodeListEnrollmentsResponse(_ context.Context, response interface{}) (interface{}, error) {
	resp := response.(*enrollpb.ListEnrollmentsResponse)

	enrollments := make([]endpoint.Enrollment, len(resp.Enrollments))
	for i, e := range resp.Enrollments {
		enrollments[i] = endpoint.Enrollment{
			ID:       e.Id,
			UserID:   e.UserId,
			CourseID: e.CourseId,
		}
	}

	return endpoint.ListEnrollmentsResponse{Enrollments: enrollments}, nil
}

