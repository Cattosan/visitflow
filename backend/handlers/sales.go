package handlers

import (
	"net/http"

	"visitflow-project/database"
	"visitflow-project/utils"

	"github.com/gin-gonic/gin"
)

// get sales from database
func GetSales(c *gin.Context) {
	data := []string{}
	rows, err := database.SQLDB.Query("SELECT full_name FROM users WHERE role = 'SALES' AND is_active = 1 ORDER BY full_name ASC")

	if err != nil {
		utils.LogBackendError.Printf("GetSales query failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch sales's people data"})
		return
	}

	defer rows.Close()

	for rows.Next() {
		var fullName string
		if err := rows.Scan(&fullName); err != nil {
			utils.LogBackendError.Printf("GetSales scan failed: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read sales's people data"})
			return
		}
		data = append(data, fullName)
	}

	if err := rows.Err(); err != nil {
		utils.LogBackendError.Printf("GetSales rows iteration failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to iterate sales data"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": data,
	})
}
