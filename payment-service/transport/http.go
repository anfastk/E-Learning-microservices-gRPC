package transport

import (
	"log"
	"net/http"
	"strings"

	"github.com/anfastk/E-Learning-microservices-gRPC/payment-service/endpoint"
	"github.com/anfastk/E-Learning-microservices-gRPC/payment-service/utils"
	"github.com/gin-gonic/gin"
)

// JWT Middleware for user authentication
func UserAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header missing"})
			c.Abort()
			return
		}

		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
		claims, err := utils.ValidateJWT(tokenStr) // reuse JWT utils from user-service or payment-service
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token"})
			c.Abort()
			return
		}

		// Save userID in context
		c.Set("userID", claims.UserID)
		c.Next()
	}
}

func NewHTTPHandler(ep endpoint.Endpoints) http.Handler {
	r := gin.Default()

	auth := r.Group("/user")
	auth.Use(UserAuthMiddleware())

	auth.POST("/create_order", func(c *gin.Context) {
		var req endpoint.CreateOrderRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if userID, ok := c.Get("userID"); ok {
			req.UserID = userID.(string)
		}

		resp, _ := ep.CreateOrderEndpoint(c.Request.Context(), req)
		c.JSON(http.StatusOK, resp)
	})

	r.GET("/payment-ui", func(c *gin.Context) {
		c.File("./payment-ui.html")
	})

	auth.POST("/verify_payment", func(c *gin.Context) {
		var req endpoint.VerifyPaymentRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		resp, _ := ep.VerifyPaymentEndpoint(c.Request.Context(), req)
		log.Println("Razorpay Details",req)
		c.JSON(http.StatusOK, resp)
	})

	auth.GET("/payments", func(c *gin.Context) {
		userID, _ := c.Get("userID")
		req := endpoint.ListPaymentsRequest{UserID: userID.(string)}

		resp, _ := ep.ListPaymentsEndpoint(c.Request.Context(), req)
		c.JSON(http.StatusOK, resp)
	})

	return r
}
