package main

import (
	"net/http"
	"ignition/auth"
	"log"
	"ignition/middleware"
)

func showHomePage(w http.ResponseWriter, r *http.Request){
	http.ServeFile(w, r, "index.html")

}



func main(){
	mux := http.NewServeMux()
	
	mux.HandleFunc("/register", auth.Register)
	mux.HandleFunc("/", showHomePage)
	mux.HandleFunc("/registered", auth.ShowRegisterPage)


	log.Fatal(http.ListenAndServe(":8080", middleware.EnableCORS(mux)))
	
}