package api

import (
	"net/http"
	"os"
	"path/filepath"

	"WEB_SITEMAP_GO/pkg/logic"
)

func FileSender(w http.ResponseWriter, r *http.Request) {
	// Получаем id из URL
	// /api/sender/{id}
	id := filepath.Base(r.URL.Path)

	// Простая защита
	if id == "" || id == "sender" {
		http.Error(w, "file id is required", http.StatusBadRequest)
		return
	}
	
	// Путь к файлу
	path := filepath.Join(logic.StorageDir, id+".txt")
	
	// Проверка существования
	if _, err := os.Stat(path); os.IsNotExist(err) {
		http.Error(w, "file not found or expired", http.StatusNotFound)
		return
	}
	
	// Заголовки для скачивания
	w.Header().Set("Content-Type", "text/plain")
	w.Header().Set(
		"Content-Disposition",
		`attachment; filename="sitemap.txt"`,
	)

	// Отдаём файл
	http.ServeFile(w, r, path)
}
