package handlers

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/utakatalp/email-activator/repositories"
)

// API key doğrulama middleware
func APIKeyAuth(clientRepo repositories.ClientRepository) gin.HandlerFunc {
	return func(c *gin.Context) {
		apiKey := c.GetHeader("Authorization")
		if apiKey == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "missing Authorization header"})
			c.Abort()
			return
		}
		fmt.Println(apiKey)
		client, err := clientRepo.GetClientByAPIKey(apiKey)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid apiKey"})
			c.Abort()
			return
		}

		// client bilgisini context’e ekle
		c.Set("client", client)

		c.Next()
	}
}
