package utils

import (
	"log"
	"os"
	"path/filepath"
	"time"

	"filesharingservice/internal/model"
	"filesharingservice/internal/repository"
)

func CleanupOldFiles(dir string, maxAge time.Duration) {
	ticker := time.NewTicker(1 * time.Hour) 
	defer ticker.Stop()

	for range ticker.C {
		var oldFiles []model.File
		cutoff := time.Now().Add(-maxAge)

		if err := repository.DB.Where("created_at < ?", cutoff).Find(&oldFiles).Error; err != nil {
			log.Println("cleanup query error:", err)
			continue
		}

		for _, f := range oldFiles {
			fullPath := filepath.Join(".", f.Path)

			if err := os.Remove(fullPath); err == nil {
				log.Println("Deleted file:", f.Path)
			} else {
				log.Println("Failed to delete:", f.Path, err)
			}

			repository.DB.Delete(&f)
		}
	}
}
