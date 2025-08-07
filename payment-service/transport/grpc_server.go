package transport

import (
	"context"

	"github.com/anfastk/E-Learning-microservices-gRPC/payment-service/endpoint"
	paymentpb "github.com/anfastk/E-Learning-microservices-gRPC/payment-service/proto"
	"github.com/go-kit/kit/transport/grpc"
)

type grpcServer struct {
	createOrder   grpc.Handler
	verifyPayment grpc.Handler
	listPayments  grpc.Handler

	paymentpb.UnimplementedPaymentServiceServer
}

func NewGRPCServer(endpoints endpoint.Endpoints) paymentpb.PaymentServiceServer {
	return &grpcServer{
		createOrder: grpc.NewServer(
			endpoints.CreateOrderEndpoint,
			decodeCreateOrderRequest,
			encodeCreateOrderResponse,
		),
		verifyPayment: grpc.NewServer(
			endpoints.VerifyPaymentEndpoint,
			decodeVerifyPaymentRequest,
			encodeVerifyPaymentResponse,
		),
		listPayments: grpc.NewServer(
			endpoints.ListPaymentsEndpoint,
			decodeListPaymentsRequest,
			encodeListPaymentsResponse,
		),
	}
}

// CreateOrder
func (s *grpcServer) CreateOrder(ctx context.Context, req *paymentpb.CreateOrderRequest) (*paymentpb.CreateOrderResponse, error) {
	_, resp, err := s.createOrder.ServeGRPC(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp.(*paymentpb.CreateOrderResponse), nil
}

func decodeCreateOrderRequest(_ context.Context, request interface{}) (interface{}, error) {
	req := request.(*paymentpb.CreateOrderRequest)
	return endpoint.CreateOrderRequest{
		UserID:   req.UserId,
		CourseID: req.CourseId,
		Amount:   req.Amount,
	}, nil
}

func encodeCreateOrderResponse(_ context.Context, response interface{}) (interface{}, error) {
	resp := response.(endpoint.CreateOrderResponse)
	return &paymentpb.CreateOrderResponse{
		OrderId: resp.OrderID,
		Message: resp.Message,
	}, nil
}

// VerifyPayment
func (s *grpcServer) VerifyPayment(ctx context.Context, req *paymentpb.VerifyPaymentRequest) (*paymentpb.VerifyPaymentResponse, error) {
	_, resp, err := s.verifyPayment.ServeGRPC(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp.(*paymentpb.VerifyPaymentResponse), nil
}

func decodeVerifyPaymentRequest(_ context.Context, request interface{}) (interface{}, error) {
	req := request.(*paymentpb.VerifyPaymentRequest)
	return endpoint.VerifyPaymentRequest{
		PaymentID: req.PaymentId,
		OrderID:   req.OrderId,
		Signature: req.Signature,
	}, nil
}

func encodeVerifyPaymentResponse(_ context.Context, response interface{}) (interface{}, error) {
	resp := response.(endpoint.VerifyPaymentResponse)
	return &paymentpb.VerifyPaymentResponse{
		Success: resp.Success,
		Message: resp.Message,
	}, nil
}

// ListPayments
func (s *grpcServer) ListPayments(ctx context.Context, req *paymentpb.ListPaymentsRequest) (*paymentpb.ListPaymentsResponse, error) {
	_, resp, err := s.listPayments.ServeGRPC(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp.(*paymentpb.ListPaymentsResponse), nil
}

func decodeListPaymentsRequest(_ context.Context, request interface{}) (interface{}, error) {
	req := request.(*paymentpb.ListPaymentsRequest)
	return endpoint.ListPaymentsRequest{
		UserID: req.UserId,
	}, nil
}

func encodeListPaymentsResponse(_ context.Context, response interface{}) (interface{}, error) {
	resp := response.(endpoint.ListPaymentsResponse)
	var payments []*paymentpb.Payment
	for _, p := range resp.Payments {
		payments = append(payments, &paymentpb.Payment{
			Id:        p.ID,
			UserId:    p.UserID,
			CourseId:  p.CourseID,
			PaymentId: p.PaymentID,
			OrderId:   p.OrderID,
			Status:    p.Status,
			Amount:    p.Amount,
		})
	}
	return &paymentpb.ListPaymentsResponse{Payments: payments}, nil
}
