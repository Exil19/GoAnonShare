package main

import (
	"filesharingservice/internal/app"
	"filesharingservice/internal/config"
	"filesharingservice/internal/repository"
	"filesharingservice/migrations"
	"filesharingservice/pkg/logger"
	"filesharingservice/pkg/utils"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func init() {
	config.LoadEnv()
	repository.ConnectToDB()
	migrations.FileMigrations()
	logger.Init()
}

func main() {
	r := gin.Default()
	defer logger.Sync()
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	r.Static("/files", "./files")

	app.InitRoutes(r)

	timeForDelete := os.Getenv("TIME")

	if timeForDelete == "" {
		timeForDelete = "24"
	}

	getTime := utils.StrToInt(timeForDelete)
	duration := time.Duration(getTime) * time.Hour

	go utils.CleanupOldFiles("./files", duration)

	logger.Log.Info("Server started", zap.String("port", port))

	if err := r.Run(":" + port); err != nil {
		logger.Log.Fatal("Failed to start server", zap.Error(err))
	}
}
