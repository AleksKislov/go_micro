package services

import (
	"go-microservice/models"
	"sync"
)

type UserService struct {
	users  map[int]models.User
	nextID int
	mu     sync.RWMutex
}

var userService *UserService
var once sync.Once

func GetUserService() *UserService {
	once.Do(func() {
		userService = &UserService{
			users:  make(map[int]models.User),
			nextID: 1,
		}
	})
	return userService
}

func (s *UserService) Create(user models.User) models.User {
	s.mu.Lock()
	defer s.mu.Unlock()

	user.ID = s.nextID
	s.nextID++
	s.users[user.ID] = user
	return user
}

func (s *UserService) GetAll() []models.User {
	s.mu.RLock()
	defer s.mu.RUnlock()

	users := make([]models.User, 0, len(s.users))
	for _, user := range s.users {
		users = append(users, user)
	}
	return users
}

func (s *UserService) GetByID(id int) (models.User, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	user, exists := s.users[id]
	return user, exists
}

func (s *UserService) Update(id int, updatedUser models.User) (models.User, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.users[id]; !exists {
		return models.User{}, false
	}

	updatedUser.ID = id
	s.users[id] = updatedUser
	return updatedUser, true
}

func (s *UserService) Delete(id int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.users[id]; !exists {
		return false
	}

	delete(s.users, id)
	return true
}
