package endpoint

import (
	"context"

	"github.com/anfastk/E-Learning-microservices-gRPC/payment-service/service"
	"github.com/go-kit/kit/endpoint"
)

type Endpoints struct {
	CreateOrderEndpoint   endpoint.Endpoint
	VerifyPaymentEndpoint endpoint.Endpoint
	ListPaymentsEndpoint  endpoint.Endpoint
}

func MakeEndpoints(s service.PaymentService) Endpoints {
	return Endpoints{
		CreateOrderEndpoint:   makeCreateOrderEndpoint(s),
		VerifyPaymentEndpoint: makeVerifyPaymentEndpoint(s),
		ListPaymentsEndpoint:  makeListPaymentsEndpoint(s),
	}
}

type CreateOrderRequest struct {
	UserID   string `json:"user_id"`
	CourseID string `json:"course_id"`
	Amount   int64  `json:"amount"`
}

type CreateOrderResponse struct {
	OrderID string `json:"order_id"`
	Message string `json:"message"`
}

func makeCreateOrderEndpoint(s service.PaymentService) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(CreateOrderRequest)
		orderID, msg := s.CreateOrder(ctx, req.UserID, req.CourseID, req.Amount)
		return CreateOrderResponse{OrderID: orderID, Message: msg}, nil
	}
}

type VerifyPaymentRequest struct {
	PaymentID string `json:"payment_id"`
	OrderID   string `json:"order_id"`
	Signature string `json:"signature"`
}

type VerifyPaymentResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

func makeVerifyPaymentEndpoint(s service.PaymentService) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(VerifyPaymentRequest)
		success, msg := s.VerifyPayment(ctx, req.PaymentID, req.OrderID, req.Signature)
		return VerifyPaymentResponse{Success: success, Message: msg}, nil
	}
}

type ListPaymentsRequest struct {
	UserID string `json:"user_id"`
}

type Payment struct {
	ID        string `json:"id"`
	UserID    string `json:"user_id"`
	CourseID  string `json:"course_id"`
	PaymentID string `json:"payment_id"`
	OrderID   string `json:"order_id"`
	Status    string `json:"status"`
	Amount    int64  `json:"amount"`
}

type ListPaymentsResponse struct {
	Payments []Payment `json:"payments"`
}

func makeListPaymentsEndpoint(s service.PaymentService) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(ListPaymentsRequest)
		payments, err := s.ListPayments(ctx, req.UserID)
		if err != nil {
			return ListPaymentsResponse{Payments: []Payment{}}, nil
		}

		var res []Payment
		for _, p := range payments {
			res = append(res, Payment{
				ID:        p.ID,
				UserID:    p.UserID,
				CourseID:  p.CourseID,
				PaymentID: p.PaymentID,
				OrderID:   p.OrderID,
				Status:    p.Status,
				Amount:    p.Amount,
			})
		}
		return ListPaymentsResponse{Payments: res}, nil
	}
}
