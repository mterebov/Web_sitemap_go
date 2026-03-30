package logic

import (
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"
)

const StorageDir = "/tmp/web_sitemap_go"

func SaveSitemap(content []byte) (string, time.Time, error) {
	err := os.MkdirAll(StorageDir, 0755)
	if err != nil {
		return "", time.Time{}, err
	}

	id := uuid.NewString()
	path := filepath.Join(StorageDir, id+".txt")

	err = os.WriteFile(path, content, 0644)
	if err != nil {
		return "", time.Time{}, err
	}

	expiresAt := time.Now().Add(time.Hour)

	time.AfterFunc(time.Hour, func() {
		_ = os.Remove(path)
	})

	return id, expiresAt, nil
}
