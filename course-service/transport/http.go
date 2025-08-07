package transport

import (
	"net/http"
	"strings"

	"github.com/anfastk/E-Learning-microservices-gRPC/course-service/endpoint"
	"github.com/anfastk/E-Learning-microservices-gRPC/course-service/utils"
	"github.com/gin-gonic/gin"
)

func AdminAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header missing"})
			c.Abort()
			return
		}

		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
		claims, err := utils.ValidateJWT(tokenStr)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired token"})
			c.Abort()
			return
		}

		c.Set("adminID", claims.AdminID)
		c.Next()
	}
}

func NewHTTPHandler(ep endpoint.Endpoints) http.Handler {
	r := gin.Default()

	r.POST("/admin/login", func(c *gin.Context) {
		var req endpoint.AdminLoginRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		resp, _ := ep.AdminLoginEndpoint(c.Request.Context(), req)
		c.JSON(http.StatusOK, resp)
	})

	admin := r.Group("/admin")
	admin.Use(AdminAuthMiddleware())

	admin.POST("/course", func(c *gin.Context) {
		var req endpoint.AddCourseRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		resp, _ := ep.AddCourseEndpoint(c.Request.Context(), req)
		c.JSON(http.StatusOK, resp)
	})

	r.GET("/courses", func(c *gin.Context) {
		resp, _ := ep.ListCoursesEndpoint(c.Request.Context(), endpoint.ListCoursesRequest{})
		c.JSON(http.StatusOK, resp)
	})

	return r
}
