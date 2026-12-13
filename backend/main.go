package main

import (
	"log"
	"os"
	"strings"

	"visitflow-project/database"
	"visitflow-project/handlers"
	"visitflow-project/middleware"
	"visitflow-project/utils"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	utils.InitLogger()

	// load our .env file
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using default values")
	}

	if os.Getenv("JWT_SECRET") == "" {
		log.Fatal("JWT_SECRET environment variable is required")
	}

	// connect database
	if err := database.ConnectDB(); err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer database.CloseDB()

	allowedOrigins := map[string]bool{
		"http://localhost:5173":  true,
		"http://127.0.0.1:5173":  true,
		"https://localhost:5173": true,
	}
	if extra := os.Getenv("CORS_ORIGINS"); extra != "" {
		for _, o := range strings.Split(extra, ",") {
			if trimmed := strings.TrimSpace(o); trimmed != "" {
				allowedOrigins[trimmed] = true
			}
		}
	}

	r := gin.Default()
	r.MaxMultipartMemory = 8 << 20

	// CORS middleware
	r.Use(func(c *gin.Context) {
		origin := c.GetHeader("Origin")

		if allowedOrigins[origin] {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Access-Control-Allow-Credentials", "true")
			c.Header("Vary", "Origin")
		}

		c.Header("Access-Control-Allow-Methods", "GET, POST, PATCH, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// auth routes
	auth := r.Group("/api/auth")
	{
		auth.POST("/login", handlers.Login)
		auth.POST("/logout", middleware.AuthMiddleware(), handlers.Logout)
	}

	// protected routes
	api := r.Group("/api/v1")
	api.Use(middleware.AuthMiddleware())
	{
		api.GET("/me", handlers.GetProfile)
		api.GET("/sales", handlers.GetSales)
		api.GET("/entities", handlers.GetEntities)
		api.POST("/logs", handlers.Flogger)

		activitiesGroup := api.Group("/activities")
		{
			activitiesGroup.GET("", handlers.GetActivities)
			activitiesGroup.POST("/add", handlers.CreateActivities)
			activitiesGroup.PATCH("/:aid", handlers.UpdateActivities)
		}
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	certFile := os.Getenv("TLS_CERT_FILE")
	keyFile := os.Getenv("TLS_KEY_FILE")
	if certFile != "" && keyFile != "" {
		log.Printf("backend running with HTTPS at https://localhost:%s", port)
		if err := r.RunTLS(":"+port, certFile, keyFile); err != nil {
			log.Fatal("Failed to start HTTPS backend:", err)
		}
		return
	}

	log.Printf("backend running at http://localhost:%s or http://127.0.0.1:%s", port, port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal("Failed to start backend:", err)
	}
}
