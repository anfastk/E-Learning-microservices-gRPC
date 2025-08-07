package transport

import (
	"net/http"
	"strings"

	"github.com/anfastk/E-Learning-microservices-gRPC/enroll-service/endpoint"
	"github.com/anfastk/E-Learning-microservices-gRPC/enroll-service/utils"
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
		claims, err := utils.ValidateJWT(tokenStr) // reuse ValidateJWT from user-service utils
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

	// Protected routes for enrollment (user only)
	auth := r.Group("/user")
	auth.Use(UserAuthMiddleware())

	auth.POST("/enroll", func(c *gin.Context) {
		var req endpoint.EnrollCourseRequest

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Override userID from JWT claims for security
		if userID, ok := c.Get("userID"); ok {
			req.UserID = userID.(string)
		}

		resp, _ := ep.EnrollCourseEndpoint(c.Request.Context(), req)
		c.JSON(http.StatusOK, resp)
	})

	auth.GET("/enrollments", func(c *gin.Context) {
		userID, _ := c.Get("userID")

		req := endpoint.ListEnrollmentsRequest{UserID: userID.(string)}

		resp, _ := ep.ListEnrollmentsEndpoint(c.Request.Context(), req)
		c.JSON(http.StatusOK, resp)
	})

	return r
}
