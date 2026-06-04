package auth

import (
	"encoding/json"
	"net/http"

	"ignition/db"

	"golang.org/x/crypto/bcrypt"
)

type RegisterRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func ShowRegisterPage(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "./register.html")
}

func Register(w http.ResponseWriter, r *http.Request) {
	// email := r.FormValue("username")
	// password := r.FormValue("password")
	// confPassword := r.FormValue("confirmPassword")

	w.Header().Set("Content-Type", "application/json")

	var req RegisterRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "invalid request body"})
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "something went wrong"})
		return
	}

	_, err = db.DB.Exec(
		"INSERT INTO users (username, email, password_hash) VALUES (?, ?, ?)",
		req.Name, req.Email, string(hash),
	)

	if err != nil {
		w.WriteHeader(http.StatusConflict)
		json.NewEncoder(w).Encode(map[string]string{"error": "email or username already registered"})
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"message": "registration successful"})


	http.Redirect(w, r, "/", http.StatusSeeOther)
	// return
}

