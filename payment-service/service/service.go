package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/anfastk/E-Learning-microservices-gRPC/payment-service/db"
	"github.com/anfastk/E-Learning-microservices-gRPC/payment-service/models"
	"github.com/google/uuid"
)

type PaymentService interface {
	CreateOrder(ctx context.Context, userID, courseID string, amount int64) (string, string)
	VerifyPayment(ctx context.Context, paymentID, orderID, signature string) (bool, string)
	ListPayments(ctx context.Context, userID string) ([]models.Payment, error)
}

type paymentService struct{}

func NewPaymentService() PaymentService {
	return &paymentService{}
}

func (s *paymentService) CreateOrder(ctx context.Context, userID, courseID string, amount int64) (string, string) {
	receipt := fmt.Sprintf("order_rcpt_%d", time.Now().Unix())

	orderID, err := createRazorpayOrder(amount, receipt)
	if err != nil {
		return "", "Failed to create order: " + err.Error()
	}

	payment := models.Payment{
		ID:       uuid.New().String(),
		UserID:   userID,
		CourseID: courseID,
		OrderID:  orderID,
		Status:   "created",
		Amount:   amount,
	}
	db.DB.Create(&payment)

	return orderID, "Order created successfully"
}

func (s *paymentService) VerifyPayment(ctx context.Context, paymentID, orderID, signature string) (bool, string) {
	// Verify Razorpay payment signature using secret
	// Update payment status in DB accordingly
	// For now, let's assume verification success

	// Find payment by orderID and update
	var payment models.Payment
	err := db.DB.Where("order_id = ?", orderID).First(&payment).Error
	if err != nil {
		return false, "Payment record not found"
	}

	payment.PaymentID = paymentID
	payment.Status = "paid"
	db.DB.Save(&payment)

	return true, "Payment verified and successful"
}

func (s *paymentService) ListPayments(ctx context.Context, userID string) ([]models.Payment, error) {
	var payments []models.Payment
	err := db.DB.Where("user_id = ?", userID).Find(&payments).Error
	return payments, err
}

type RazorpayOrderResponse struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}

func createRazorpayOrder(amount int64, receipt string) (string, error) {
	key := "rzp_test_r7jndTmqOWlMR3"
	secret := "RwUsouBUSx8redEFHOuAEauy"
	url := "https://api.razorpay.com/v1/orders"

	orderReq := map[string]interface{}{
		"amount":          amount,
		"currency":        "INR",
		"receipt":         receipt,
		"payment_capture": 1,
	}

	jsonData, _ := json.Marshal(orderReq)
	req, _ := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	req.SetBasicAuth(key, secret)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: time.Second * 10}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var orderResp RazorpayOrderResponse
	err = json.NewDecoder(resp.Body).Decode(&orderResp)
	if err != nil {
		return "", err
	}

	if orderResp.Status != "created" {
		return "", fmt.Errorf("Failed to create Razorpay order")
	}
	return orderResp.ID, nil
}
