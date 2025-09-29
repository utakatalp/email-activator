package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/utakatalp/email-activator/models"
	"github.com/utakatalp/email-activator/services"
)

func VerifyEmail(service services.VerificationService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			Email string `json:"email" binding:"required,email"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// middleware’den client’i al
		clientVal, exists := c.Get("client")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "client not found in context"})
			return
		}
		client := clientVal.(models.Client)

		_, err := service.StartVerification(client, req.Email)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Activation email sent"})
	}
}
func ActivateEmail(service services.VerificationService) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.Query("token")
		if token == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "missing token"})
			return
		}

		email, err := service.CompleteVerification(token)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message": "Email verified",
			"email":   email,
		})
	}
}
