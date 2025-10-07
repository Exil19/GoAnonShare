package app

import (
	"filesharingservice/internal/handlers"

	"github.com/gin-gonic/gin"
)

func InitRoutes(r *gin.Engine) {
	file := r.Group("/api")

	{
		file.POST("/upload", handlers.UploadFile)
		file.GET("/download/:filename", handlers.DownloadFile)
		file.GET("/", handlers.GetAllUserFiles)
		file.DELETE("/file/:id", handlers.DeleteFile)
	}
}
