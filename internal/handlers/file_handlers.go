package handlers

import (
	"filesharingservice/internal/model"
	"filesharingservice/internal/repository"
	"filesharingservice/pkg/logger"
	"filesharingservice/pkg/utils"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

func UploadFile(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file is required"})
		return
	}
	userIP := c.ClientIP()
	ext := strings.ToLower(filepath.Ext(file.Filename))

	uniqueName := uuid.New().String() + ext
	uniquePath := "files/" + uniqueName

	os.MkdirAll("files", os.ModePerm)

	if err := c.SaveUploadedFile(file, uniquePath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save file"})
		return
	}

	saveFile := model.File{
		Name:     uniqueName,
		Path:     "/" + uniquePath,
		Size:     file.Size,
		UserIP:   userIP,
		MimeType: file.Header.Get("Content-Type"),
		IsPublic: true,
	}

	if err := repository.DB.Create(&saveFile).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save to database"})
		return
	}

	scheme := "http://"
	if c.Request.TLS != nil {
		scheme = "https://"
	}
	downloadURL := scheme + c.Request.Host + saveFile.Path

	logger.Log.Info("File uploaded successfully",
		zap.String("original_filename", file.Filename),
		zap.String("stored_as", uniqueName),
		zap.String("path", uniquePath),
		zap.Int64("size", file.Size),
		zap.String("mimetype", file.Header.Get("Content-Type")),
		zap.String("IP Addres", userIP),
	)

	c.JSON(http.StatusOK, gin.H{
		"message": "file uploaded successfully",
		"url":     downloadURL,
	})
}

func DownloadFile(c *gin.Context) {
	filename := c.Param("filename")
	ip := c.ClientIP()

	var file model.File
	if err := repository.DB.Where("name = ?", filename).First(&file).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "file not found"})
		return
	}

	var existing model.FileDownload
	if err := repository.DB.
		Where("file_id = ? AND ip_address = ?", file.ID, ip).
		First(&existing).Error; err == nil {
		logger.Log.Info("File downloaded again (not counted)",
			zap.String("filename", file.Name),
			zap.String("ip", ip),
		)
		c.File(filepath.Join(".", file.Path))
		return
	}

	repository.DB.Create(&model.FileDownload{
		FileID:    file.ID,
		IPAddress: ip,
	})

	repository.DB.Model(&file).UpdateColumn("downloads", file.Downloads+1)

	logger.Log.Info("File downloaded (counted)",
		zap.String("filename", file.Name),
		zap.String("ip", ip),
		zap.Uint("downloads_total", file.Downloads+1),
	)

	c.File(filepath.Join(".", file.Path))
}

func GetAllUserFiles(c *gin.Context) {
	var files []model.File
	userIP := c.ClientIP()

	if err := repository.DB.Where("user_ip = ?", userIP).Find(&files).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "fieled to search files"})
		return
	}

	c.JSON(http.StatusOK, files)
}

func DeleteFile(c *gin.Context) {
	var file model.File
	id := utils.StrToInt(c.Param("id"))

	if err := repository.DB.Where("id = ?", id).First(&file).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "file not found"})
		return
	}

	if c.ClientIP() != file.UserIP {
		c.JSON(http.StatusBadRequest, gin.H{"error": "you cannot delete this file because it was not created by you"})
		return
	}

	if err := repository.DB.Delete(&file).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete file"})

		logger.Log.Info("Failed to delete file",
			zap.String("original_filename", file.Name),
			zap.String("error: ", err.Error()),
			zap.String("ClientIP: ", c.ClientIP()),
		)

		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "file deleted successfully"})
}
