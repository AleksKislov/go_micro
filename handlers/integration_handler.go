package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"go-microservice/services"
	"go-microservice/utils"

	"github.com/gorilla/mux"
)

// UploadFileHandler загружает файл в MinIO
func UploadFileHandler(w http.ResponseWriter, r *http.Request) {
	integrationService, err := services.GetIntegrationService()
	if err != nil {
		http.Error(w, fmt.Sprintf("Integration service error: %v", err), http.StatusInternalServerError)
		return
	}

	// Парсим multipart form
	err = r.ParseMultipartForm(10 << 20) // 10 MB max
	if err != nil {
		http.Error(w, "Failed to parse multipart form", http.StatusBadRequest)
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "Failed to get file from form", http.StatusBadRequest)
		return
	}
	defer file.Close()

	// Читаем содержимое файла
	buf := bytes.NewBuffer(nil)
	size, err := io.Copy(buf, file)
	if err != nil {
		http.Error(w, "Failed to read file", http.StatusInternalServerError)
		return
	}

	// Загружаем файл в MinIO
	err = integrationService.UploadFile(header.Filename, buf, size, header.Header.Get("Content-Type"))
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to upload file: %v", err), http.StatusInternalServerError)
		return
	}

	// Асинхронное логирование
	go utils.LogUserAction("UPLOAD_FILE", 0)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message":  "File uploaded successfully",
		"filename": header.Filename,
	})
}

// ListFilesHandler возвращает список файлов из MinIO
func ListFilesHandler(w http.ResponseWriter, r *http.Request) {
	integrationService, err := services.GetIntegrationService()
	if err != nil {
		http.Error(w, fmt.Sprintf("Integration service error: %v", err), http.StatusInternalServerError)
		return
	}

	files, err := integrationService.ListFiles()
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to list files: %v", err), http.StatusInternalServerError)
		return
	}

	// Асинхронное логирование
	go utils.LogUserAction("LIST_FILES", 0)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"files": files,
		"count": len(files),
	})
}

// DownloadFileHandler скачивает файл из MinIO
func DownloadFileHandler(w http.ResponseWriter, r *http.Request) {
	integrationService, err := services.GetIntegrationService()
	if err != nil {
		http.Error(w, fmt.Sprintf("Integration service error: %v", err), http.StatusInternalServerError)
		return
	}

	vars := mux.Vars(r)
	filename := vars["filename"]

	object, err := integrationService.DownloadFile(filename)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to download file: %v", err), http.StatusInternalServerError)
		return
	}
	defer object.Close()

	// Асинхронное логирование
	go utils.LogUserAction("DOWNLOAD_FILE", 0)

	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
	w.Header().Set("Content-Type", "application/octet-stream")

	_, err = io.Copy(w, object)
	if err != nil {
		http.Error(w, "Failed to write file", http.StatusInternalServerError)
		return
	}
}

// DeleteFileHandler удаляет файл из MinIO
func DeleteFileHandler(w http.ResponseWriter, r *http.Request) {
	integrationService, err := services.GetIntegrationService()
	if err != nil {
		http.Error(w, fmt.Sprintf("Integration service error: %v", err), http.StatusInternalServerError)
		return
	}

	vars := mux.Vars(r)
	filename := vars["filename"]

	err = integrationService.DeleteFile(filename)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to delete file: %v", err), http.StatusInternalServerError)
		return
	}

	// Асинхронное логирование
	go utils.LogUserAction("DELETE_FILE", 0)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message":  "File deleted successfully",
		"filename": filename,
	})
}
