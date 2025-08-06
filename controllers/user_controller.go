package controllers

import (
	"encoding/json"
	"log"
	"myapp/models"
	"myapp/services"
	"net/http"
	"path/filepath"
)

var userService *services.UserService

func InitUserService(dbPath string) {
	absPath, _ := filepath.Abs(dbPath)
	log.Println("✅ Using database at:", absPath)

	userService = services.NewUserService(dbPath)

	// Insert some sample users if table empty
	users, _ := userService.GetUsers()
	if len(users) == 0 {
		userService.AddUser("Lucas", "lucas@email.com")
		userService.AddUser("João", "joao@email.com")
	}
}

func GetUsers(w http.ResponseWriter, r *http.Request) {
	users, err := userService.GetUsers()
	if err != nil {
		http.Error(w, "Error fetching users", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

func AddUser(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		http.Error(writer, "Only POST method allowed", http.StatusMethodNotAllowed)
		return
	}
	user := models.User{}
	err := json.NewDecoder(request.Body).Decode(&user)
	if err != nil {
		http.Error(writer, "Invalid request body", http.StatusBadRequest)
		return
	}
	createdUser, err := userService.AddUser(user.Name, user.Email)
	if err != nil {
		http.Error(writer, "Failed to add user", http.StatusInternalServerError)
		return
	}
	writer.WriteHeader(http.StatusCreated)
	json.NewEncoder(writer).Encode(createdUser) // if you want to return the created user

}
