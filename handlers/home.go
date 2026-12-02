package handlers

import (
	"html/template"
	"log"
	"net/http"

	"groupie-tracker/models"
	"groupie-tracker/services"
)

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.Error(w, "404 Not Found", http.StatusNotFound)
		return
	}

	cached, err := services.GetArtists()
	if err != nil {
		http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
		return
	}

	// Work on a copy so sorting here doesn't reorder the shared
	// cache that every other visitor is reading from.
	artists := make([]models.Artist, len(cached))
	copy(artists, cached)

	query := r.URL.Query().Get("search")
	field := r.URL.Query().Get("field")
	order := r.URL.Query().Get("sort")

	if query != "" {
		artists = services.SearchArtists(query, artists)
	}

	services.SortArtists(artists, field, order)

	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		log.Println("HomeHandler: could not load template:", err)
		http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
		return
	}

	data := models.PageData{
		Artists: artists,
		Query:   query,
		Order:   order,
		Field:   field,
	}

	if err := tmpl.Execute(w, data); err != nil {
		log.Println("HomeHandler: could not render page:", err)
	}
}
