package routes

import (
	"loginsystem/handlers"
	"net/http"
)

func RegisterRoutes() {
	http.HandleFunc("/login", handlers.Login_Attempt)
	http.HandleFunc("/profile", handlers.HandlerUser)
	http.HandleFunc("/users_list", handlers.HandlerProduct)
	http.HandleFunc("/insert", handlers.InsertData)
	http.HandleFunc("/change_password", handlers.ChangePassword)
	http.HandleFunc("/delete", handlers.DeleteData)

	http.ListenAndServe(":9000", nil)
}
