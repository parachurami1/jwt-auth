package storage

import (
	"jwt-auth/db"
	"jwt-auth/models"
	"log"
	"strings"
)

func CreateUser(email, password string) models.User {
	row := db.DB.QueryRow("INSERT INTO users (email, password) VALUES ($1, $2) RETURNING email", strings.ToLower(email), password)
	var user = models.User{}
	err := row.Scan(&user.Email)
	if err != nil {
		log.Fatal(err)
	}
	return user
}

func GetUserByEmail(email string) (models.User, error) {
	row := db.DB.QueryRow("SELECT * FROM users WHERE email=$1", email)
	var user = models.User{}
	err := row.Scan(&user.ID, &user.Email, &user.Password)
	if err != nil {
		return models.User{}, err
	}
	return user, nil
}
