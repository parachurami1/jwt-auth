package handlers

import (
	"encoding/json"
	"fmt"
	"jwt-auth/auth"
	"jwt-auth/storage"
	"net"
	"net/http"
	"strings"

	"golang.org/x/crypto/bcrypt"
	"golang.org/x/time/rate"
)

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Server is running")
}

func RegisterUserHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	var temp struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	err := json.NewDecoder(r.Body).Decode(&temp)
	if err != nil {
		fmt.Println(err)
		http.Error(w, "Invalid payload", http.StatusBadRequest)
		return
	}
	pass, err := bcrypt.GenerateFromPassword([]byte(temp.Password), bcrypt.DefaultCost)
	if err != nil {
		fmt.Println(err)
		http.Error(w, "Server error", http.StatusInternalServerError)
	}
	storage.CreateUser(temp.Email, string(pass))
	w.WriteHeader(http.StatusCreated)
	fmt.Fprintf(w, "User created")
}

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	var temp struct {
		Email    string
		Password string
	}
	err := json.NewDecoder(r.Body).Decode(&temp)
	if err != nil {
		fmt.Println(err)
		http.Error(w, "Invalid payload", http.StatusBadRequest)
		return
	}
	pass, erro := storage.GetUserByEmail(temp.Email)
	if erro != nil {
		fmt.Println(erro)
		http.Error(w, "Error in the backend", http.StatusInternalServerError)
		return
	}
	err = bcrypt.CompareHashAndPassword([]byte(pass.Password), []byte(temp.Password))
	if err != nil {
		http.Error(w, "Invalid Credentials", http.StatusUnauthorized)
		return
	}
	token, err := auth.GenerateToken(pass.ID)
	if err != nil {
		fmt.Println(err)
		http.Error(w, "Could not generate JWT token", http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(map[string]string{
		"token": token,
	})

}

func AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token_header := r.Header.Get("Authorization")
		token_header = strings.TrimPrefix(token_header, "Bearer ")
		token, err := auth.ParseToken(token_header)
		if err != nil {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		if !token.Valid {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	}
}

func getIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		fmt.Printf("%s", err.Error())
	}
	return host
}

func RateLimit(next http.Handler, limit rate.Limit, burst int) http.HandlerFunc {
	lst := make(map[string]*rate.Limiter)
	return func(w http.ResponseWriter, r *http.Request) {
		ip := getIP(r)
		limiter, exists := lst[ip]
		if !exists {
			lst[ip] = rate.NewLimiter(limit, burst)
			limiter = lst[ip]
		}

		if !limiter.Allow() {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusTooManyRequests)
			json.NewEncoder(w).Encode(map[string]string{
				"error": "Too Many requests",
			})
			return
		}
		next.ServeHTTP(w, r)
	}
}
