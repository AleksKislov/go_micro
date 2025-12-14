package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"go-microservice/models"
	"go-microservice/services"
	"go-microservice/utils"

	"github.com/gorilla/mux"
	"golang.org/x/time/rate"
)

var (
	userService = services.GetUserService()
	limiter     = rate.NewLimiter(rate.Limit(100000), 100000)
)

// RateLimitMiddleware ограничивает количество запросов
func RateLimitMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !limiter.Allow() {
			http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// GetUsersHandler возвращает список всех пользователей
func GetUsersHandler(w http.ResponseWriter, r *http.Request) {
	users := userService.GetAll()

	// Асинхронное логирование
	go utils.LogUserAction("GET_ALL", 0)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

// GetUserHandler возвращает конкретного пользователя по ID
func GetUserHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	user, exists := userService.GetByID(id)
	if !exists {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	// Асинхронное логирование
	go utils.LogUserAction("GET", id)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

// CreateUserHandler создает нового пользователя
func CreateUserHandler(w http.ResponseWriter, r *http.Request) {
	var user models.User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Валидация
	if user.Name == "" || user.Email == "" {
		http.Error(w, "Name and Email are required", http.StatusBadRequest)
		return
	}

	// Сохранение пользователя (присваивается ID)
	savedUser := userService.Create(user)

	// Асинхронное логирование (после присвоения ID)
	go utils.LogUserAction("CREATE", savedUser.ID)

	// Асинхронная отправка уведомления
	go utils.SendNotification("User created: " + savedUser.Name)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(savedUser)
}

// UpdateUserHandler обновляет данные пользователя
func UpdateUserHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	var user models.User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Валидация
	if user.Name == "" || user.Email == "" {
		http.Error(w, "Name and Email are required", http.StatusBadRequest)
		return
	}

	updatedUser, exists := userService.Update(id, user)
	if !exists {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	// Асинхронное логирование
	go utils.LogUserAction("UPDATE", id)

	// Асинхронная отправка уведомления
	go utils.SendNotification("User updated: " + updatedUser.Name)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(updatedUser)
}

// DeleteUserHandler удаляет пользователя
func DeleteUserHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	success := userService.Delete(id)
	if !success {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	// Асинхронное логирование
	go utils.LogUserAction("DELETE", id)

	// Асинхронная отправка уведомления
	go utils.SendNotification("User deleted")

	w.WriteHeader(http.StatusNoContent)
}
