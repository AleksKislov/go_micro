package utils

import (
	"fmt"
	"log"
	"time"
)

// LogUserAction логирует действия пользователя асинхронно
func LogUserAction(action string, userID int) {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	logMessage := fmt.Sprintf("[AUDIT] %s | Action: %s | UserID: %d", timestamp, action, userID)
	log.Println(logMessage)
}

// SendNotification отправляет уведомление асинхронно
func SendNotification(message string) {
	// Симуляция отправки уведомления
	time.Sleep(10 * time.Millisecond)
	log.Printf("[NOTIFICATION] %s", message)
}
