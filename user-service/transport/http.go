package transport

import (
	"net/http"

	"github.com/anfastk/E-Learning-microservices-gRPC/user-service/endpoint"
	"github.com/gin-gonic/gin"
)

func NewHTTPHandler(ep endpoint.Endpoints) http.Handler {
	r := gin.Default()

	r.POST("/signup", func(c *gin.Context) {
		var req endpoint.SignupRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		resp, _ := ep.SignupEndpoint(c.Request.Context(), req)
		c.JSON(http.StatusOK, resp)
	})

	r.POST("/login", func(c *gin.Context) {
		var req endpoint.LoginRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		resp, _ := ep.LoginEndpoint(c.Request.Context(), req)
		c.JSON(http.StatusOK, resp)
	})

	return r
}
