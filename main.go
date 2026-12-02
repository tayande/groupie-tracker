package main

import (
	"log"
	"net/http"
	"os"

	"groupie-tracker/handlers"
)

func main() {
	http.HandleFunc("/", handlers.HomeHandler)
	http.HandleFunc("/artist/", handlers.ArtistHandler)

	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	// Render sets PORT for us. On your own computer it's empty, so use 8080.
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Println("Server started on http://localhost:" + port)

	// log.Fatal prints the reason and stops if the server can't start.
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
