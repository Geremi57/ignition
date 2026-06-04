package auth

import (
	"encoding/json"
	"net/http"

)

type RegisterRequest struct{
	Name   string `json:"name"`
	Email  string `json:"email"`
	Password string `json:"password"`

}

func ShowRegisterPage(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "./register.html")
}

func Register(w http.ResponseWriter, r *http.Request) {
	// email := r.FormValue("username")
	// password := r.FormValue("password")
	// confPassword := r.FormValue("confirmPassword")

	if password == "" || email == "" || confPassword == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"error": "all fields are required",
		})
		return
	}

	w.WriteHeader(http.StatusOK)
    json.NewEncoder(w).Encode(map[string]string{
        "message": "registration successful",
    })

	http.Redirect(w, r, "/", http.StatusSeeOther)
	// return
}
