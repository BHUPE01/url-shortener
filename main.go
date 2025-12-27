package main

import (
    "log"
    "net/http"

    "github.com/BHUPE01/url-shortener/db"
    "github.com/BHUPE01/url-shortener/handlers"

    "github.com/gorilla/mux"
)


func main() {
	db.ConnectMongo()

	r := mux.NewRouter()

	r.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./static/index.html")
	})

	r.PathPrefix("/static/").Handler(
		http.StripPrefix("/static/", http.FileServer(http.Dir("./static"))),
	)

	r.HandleFunc("/shorten", handlers.ShortenURL).Methods("POST")
	r.HandleFunc("/r/{code}", handlers.RedirectURL).Methods("GET")
	r.HandleFunc("/url/{code}", handlers.GetURLInfo).Methods("GET")

	log.Println("Server running on port 3000")
	log.Fatal(http.ListenAndServe(":3000", r))
}
