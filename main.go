package main

import (
	"fmt"
	"jwt-auth/db"
	"jwt-auth/handlers"
	"net/http"

	"golang.org/x/time/rate"
)

func main() {
	db.Connect_db()

	mux := http.NewServeMux()

	mux.HandleFunc("/", handlers.AuthMiddleware(handlers.HomeHandler))
	mux.HandleFunc("/register", handlers.RegisterUserHandler)
	mux.HandleFunc("/login", handlers.LoginHandler)

	handler := handlers.RateLimit(mux, rate.Limit(2), 10)
	fmt.Println("Server running on http://localhost:8080")
	http.ListenAndServe(":8080", handler)
}
