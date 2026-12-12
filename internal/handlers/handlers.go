package handlers

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

// Содержимое файла отправляется браузеру.
func HomeHandler(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "index.html")
}

// Парсим html-форму из файла
func UploadHandler(w http.ResponseWriter, r *http.Request) {
	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		http.Error(w, "Error parsing multipart form", http.StatusInternalServerError)
		return
	}
	// Получение файла
	file, header, err := r.FormFile("myFile")
	if err != nil {
		http.Error(w, "Error getting file", http.StatusInternalServerError)
		return
	}
	defer file.Close()
	// читаем данные из файла
	data, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "Error reading file", http.StatusInternalServerError)
		return
	}
	// авоопределение из пакета
	result, err := service.AutoMorse(string(data))
	if err != nil {
		http.Error(w, "Error converting file", http.StatusInternalServerError)
		return
	}
	// создаем локальный файл и генерируем дату и время
	ext := filepath.Ext(header.Filename)
	filename := time.Now().UTC().Format("20060102_150405") + ext
	if err := os.WriteFile(filename, []byte(result), 0o644); err != nil {
		http.Error(w, "Error creating file", http.StatusInternalServerError)
		return
	}
	// возвращаем результат
	fmt.Fprint(w, result)

}
