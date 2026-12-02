package handlers

import (
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"

	"groupie-tracker/models"
	"groupie-tracker/services"
)

func ArtistHandler(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/artist/")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "400 Bad Request", http.StatusBadRequest)
		return
	}

	artists, err := services.GetArtists()
	if err != nil {
		http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
		return
	}

	// Check the artist exists before asking the API for concerts.
	artist, found := services.FindArtistByID(id, artists)
	if !found {
		http.Error(w, "404 Not Found", http.StatusNotFound)
		return
	}

	relation, err := services.GetRelation(id)
	if err != nil {
		http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
		return
	}

	tmpl, err := template.ParseFiles("templates/artist.html")
	if err != nil {
		log.Println("ArtistHandler: could not load template:", err)
		http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
		return
	}

	data := models.ArtistPageData{
		Artist:   *artist,
		Relation: relation,
	}

	if err := tmpl.Execute(w, data); err != nil {
		log.Println("ArtistHandler: could not render page:", err)
	}
}
