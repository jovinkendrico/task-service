package middleware

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strings"

	"task-service/internal/models"

	"github.com/gin-gonic/gin"
)

const AuthServiceURL = "http://localhost:8081"

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header required"})
			c.Abort()
			return
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenString == authHeader {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Bearer token required"})
			c.Abort()
			return
		}

		// Validate token with auth service
		reqBody := models.ValidateTokenRequest{
			Token: tokenString,
		}

		jsonData, err := json.Marshal(reqBody)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to marshal request"})
			c.Abort()
			return
		}

		resp, err := http.Post(AuthServiceURL+"/auth/validate", "application/json", bytes.NewBuffer(jsonData))
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to validate token"})
			c.Abort()
			return
		}
		defer resp.Body.Close()

		var validateResp models.ValidateTokenResponse
		if err := json.NewDecoder(resp.Body).Decode(&validateResp); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to decode response"})
			c.Abort()
			return
		}

		if !validateResp.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			c.Abort()
			return
		}

		c.Set("user_id", validateResp.UserID)
		c.Next()
	}
} 