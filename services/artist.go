package services

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"groupie-tracker/models"
)

var artistsURL = "https://groupietrackers.herokuapp.com/api/artists"

// client gives up after 10 seconds instead of waiting forever
// if the API is slow or not responding.
var client = &http.Client{Timeout: 10 * time.Second}

func GetArtists() ([]models.Artist, error) {
	if len(artistCache) > 0 {
		return artistCache, nil
	}

	resp, err := client.Get(artistsURL)
	if err != nil {
		log.Println("GetArtists: request failed:", err)
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Println("GetArtists: API returned status", resp.StatusCode)
		return nil, fmt.Errorf("artists API returned status %d", resp.StatusCode)
	}

	var artists []models.Artist

	err = json.NewDecoder(resp.Body).Decode(&artists)
	if err != nil {
		log.Println("GetArtists: could not read JSON:", err)
		return nil, err
	}

	artistCache = artists

	return artists, nil
}
