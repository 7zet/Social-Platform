package repositories

import (
	"social-platform/database"
	"social-platform/models"
)

// USER yaratish funksiyasi
func CreateUser(user models.User) (int, error) {
	query := "INSERT INTO users (username, email, password) VALUES ($1, $2, $3) RETURNING id"
	var id int
	err := database.DB.QueryRow(query, user.Username, user.Email, user.Password).Scan(&id)
	return id, err
}


// ID bilan USER ni olish funksiyasi
func GetUserByID(id int) (models.User, error) {
	query := "SELECT id, username, email, coins FROM users WHERE id = $1"
	var user models.User
	err := database.DB.QueryRow(query, id).Scan(&user.ID, &user.Username, &user.Email, &user.Coins)
	return user, err
}

// Email bilan USER ni olish funksiyasi
func GetUserByEmail(email string) (models.User, error) {
	query := "SELECT id, username, email, password, coins FROM users WHERE email = $1"

	var user models.User
	err := database.DB.QueryRow(query, email).Scan(&user.ID, &user.Username, &user.Email, &user.Password, &user.Coins)
	return user, err
}

