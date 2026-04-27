package routes

import (
	"databaseconnect/handlers"
	"databaseconnect/middlewares"
	"net/http"
)

func RegisterRoutes() {

	http.Handle("/data", middlewares.CheckAPI(handlers.HandlerData))
	
}