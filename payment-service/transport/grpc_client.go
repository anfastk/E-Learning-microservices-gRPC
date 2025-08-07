package transport

import (
	"context"

	"github.com/anfastk/E-Learning-microservices-gRPC/payment-service/endpoint"
	paymentpb "github.com/anfastk/E-Learning-microservices-gRPC/payment-service/proto"
	grpctransport "github.com/go-kit/kit/transport/grpc"
	"google.golang.org/grpc"
)

func NewGRPCClient(conn *grpc.ClientConn) endpoint.Endpoints {
	return endpoint.Endpoints{
		CreateOrderEndpoint: grpctransport.NewClient(
			conn,
			"payment.PaymentService",
			"CreateOrder",
			encodeCreateOrderRequest,
			decodeCreateOrderResponse,
			paymentpb.CreateOrderResponse{},
		).Endpoint(),

		VerifyPaymentEndpoint: grpctransport.NewClient(
			conn,
			"payment.PaymentService",
			"VerifyPayment",
			encodeVerifyPaymentRequest,
			decodeVerifyPaymentResponse,
			paymentpb.VerifyPaymentResponse{},
		).Endpoint(),

		ListPaymentsEndpoint: grpctransport.NewClient(
			conn,
			"payment.PaymentService",
			"ListPayments",
			encodeListPaymentsRequest,
			decodeListPaymentsResponse,
			paymentpb.ListPaymentsResponse{},
		).Endpoint(),
	}
}

func encodeCreateOrderRequest(_ context.Context, request interface{}) (interface{}, error) {
	req := request.(endpoint.CreateOrderRequest)
	return &paymentpb.CreateOrderRequest{
		UserId:   req.UserID,
		CourseId: req.CourseID,
		Amount:   req.Amount,
	}, nil
}

func decodeCreateOrderResponse(_ context.Context, response interface{}) (interface{}, error) {
	resp := response.(*paymentpb.CreateOrderResponse)
	return endpoint.CreateOrderResponse{
		OrderID: resp.OrderId,
		Message: resp.Message,
	}, nil
}

func encodeVerifyPaymentRequest(_ context.Context, request interface{}) (interface{}, error) {
	req := request.(endpoint.VerifyPaymentRequest)
	return &paymentpb.VerifyPaymentRequest{
		PaymentId: req.PaymentID,
		OrderId:   req.OrderID,
		Signature: req.Signature,
	}, nil
}

func decodeVerifyPaymentResponse(_ context.Context, response interface{}) (interface{}, error) {
	resp := response.(*paymentpb.VerifyPaymentResponse)
	return endpoint.VerifyPaymentResponse{
		Success: resp.Success,
		Message: resp.Message,
	}, nil
}

func encodeListPaymentsRequest(_ context.Context, request interface{}) (interface{}, error) {
	req := request.(endpoint.ListPaymentsRequest)
	return &paymentpb.ListPaymentsRequest{
		UserId: req.UserID,
	}, nil
}

func decodeListPaymentsResponse(_ context.Context, response interface{}) (interface{}, error) {
	resp := response.(*paymentpb.ListPaymentsResponse)
	var payments []endpoint.Payment
	for _, p := range resp.Payments {
		payments = append(payments, endpoint.Payment{
			ID:        p.Id,
			UserID:    p.UserId,
			CourseID:  p.CourseId,
			PaymentID: p.PaymentId,
			OrderID:   p.OrderId,
			Status:    p.Status,
			Amount:    p.Amount,
		})
	}
	return endpoint.ListPaymentsResponse{Payments: payments}, nil
}
