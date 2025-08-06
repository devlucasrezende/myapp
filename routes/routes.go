package routes

import (
	"log"
	"myapp/controllers"
	"net/http"
)

func HandleRequests() {
	controllers.InitUserService("users.db")
	http.HandleFunc("/users", controllers.GetUsers)
	http.HandleFunc("/users/add", controllers.AddUser)
	log.Println("Server running on http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
