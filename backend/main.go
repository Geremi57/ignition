package main

import (
	"ignition/auth"
	"ignition/db"
	"ignition/middleware"
	"log"
	"net/http"
)

func showHomePage(w http.ResponseWriter, r *http.Request){
	http.ServeFile(w, r, "index.html")

}



func main(){

	db.Setup()
	mux := http.NewServeMux()
	
	mux.HandleFunc("/register", auth.Register)
	mux.HandleFunc("/", showHomePage)
	mux.HandleFunc("/login", auth.Login)
	mux.HandleFunc("/registered", auth.ShowRegisterPage)


	log.Fatal(http.ListenAndServe(":8080", middleware.EnableCORS(mux)))
	
}