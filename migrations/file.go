package migrations

import (
	"filesharingservice/internal/model"
	"filesharingservice/internal/repository"
)

func FileMigrations() {
	repository.DB.AutoMigrate(&model.File{}, &model.FileDownload{})
}
