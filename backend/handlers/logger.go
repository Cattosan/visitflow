package handlers

import (
	"fmt"
	"net/http"

	"visitflow-project/utils"

	"github.com/gin-gonic/gin"
)

// add logs from frontend
func Flogger(c *gin.Context) {
	var payload struct {
		Level   string `json:"level"`
		Message string `json:"message"`
		Source  string `json:"address"`
	}

	if err := c.ShouldBindJSON(&payload); err != nil {
		utils.LogBackendError.Printf("Invalid Log Format: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid log format"})
		return
	}

	// format for the logs
	formattedMessage := fmt.Sprintf("[%s] %s", payload.Source, payload.Message)

	if payload.Level == "error" {
		utils.LogFrontendError.Println(formattedMessage)
	} else {
		utils.LogFrontendInfo.Println(formattedMessage)
	}

	c.JSON(http.StatusOK, gin.H{"status": "logged"})
}
