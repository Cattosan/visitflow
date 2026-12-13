package utils

import (
	"io"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"gopkg.in/natefinch/lumberjack.v2"
)

// global loggers to call from anywhere the app
var (
	LogBackendInfo   *log.Logger
	LogBackendError  *log.Logger
	LogFrontendInfo  *log.Logger
	LogFrontendError *log.Logger
)

func InitLogger() {
	backendLogFile := &lumberjack.Logger{
		Filename:   "./logs/visitflow-backend.log", // the main log file for backend
		MaxSize:    10,
		MaxBackups: 5,
		MaxAge:     30,
		Compress:   true,
	}

	frontendLogFile := &lumberjack.Logger{
		Filename:   "./logs/visitflow-frontend.log", // The main log file for frontend
		MaxSize:    10,
		MaxBackups: 5,
		MaxAge:     30,
		Compress:   true,
	}

	// THE MultiWriter (prints on terminal and log files)
	multiWriter := io.MultiWriter(os.Stdout, backendLogFile)

	// set up the custom global loggers with prefixes
	LogBackendInfo = log.New(multiWriter, "[BACKEND-INFO] ", log.Ldate|log.Ltime)
	LogBackendError = log.New(multiWriter, "[BACKEND-ERROR] ", log.Ldate|log.Ltime|log.Lshortfile)

	LogFrontendInfo = log.New(frontendLogFile, "[FRONTEND-INFO] ", log.Ldate|log.Ltime)
	LogFrontendError = log.New(frontendLogFile, "[FRONTEND-ERROR] ", log.Ldate|log.Ltime)

	// tell Gin to route its HTTP traffic logs into this file too
	gin.DefaultWriter = multiWriter
	gin.DefaultErrorWriter = multiWriter
}
