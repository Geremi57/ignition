package auth

import (
	"encoding/json"
	"net/http"
	"os"
	"time"

	"ignition/db"

	"github.com/golang-jwt/jwt"
	"golang.org/x/crypto/bcrypt"
)


var jwtSecret = []byte(os.Getenv("JWT_SECRET"))

type LoginRequest struct {
	// Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func Login(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var log LoginRequest

	if err := json.NewDecoder(r.Body).Decode(&log); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "invalid request body"})
		return
	}

	var id int
	var username, passwordHash string

	err := db.DB.QueryRow(
		"SELECT id, username, password_hash FROM users WHERE email = ?",
		log.Email).Scan(&id, &username, &passwordHash)
	if err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "invalid email or password"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(log.Password)); err != nil {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "invalid email or password"})
		return
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":      id,
		"username": username,
		"email":    log.Email,
		"exp":      time.Now().Add(24 * time.Hour).Unix(),
	})

	tokenString, err := token.SignedString(jwtSecret)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "something went wrong"})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "login successful",
		"token":   tokenString,
		"user": map[string]interface{}{
			"id":       id,
			"username": username,
			"email":    log.Email,
		},
	})

	http.Redirect(w, r, "/", http.StatusSeeOther)
}
