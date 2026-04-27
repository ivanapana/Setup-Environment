package routes

import (
	"learnwebserver/handlers"
	"net/http"
)

func RegisterRoutes() {
	http.HandleFunc("/hello", handlers.Handlercoba)
	http.HandleFunc("/", handlers.Handlerutama)
	http.HandleFunc("/profile", handlers.Handlerprofile)
	http.ListenAndServe(":8080", nil)
}
