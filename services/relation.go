package services

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"groupie-tracker/models"
)

var relationBaseURL = "https://groupietrackers.herokuapp.com/api/relation/"

func GetRelation(id int) (models.Relation, error) {
	// Check the cache while holding the lock.
	relationMu.Lock()
	relation, exists := relationCache[id]
	relationMu.Unlock()

	if exists {
		return relation, nil
	}

	resp, err := client.Get(relationBaseURL + strconv.Itoa(id))
	if err != nil {
		log.Println("GetRelation: request failed:", err)
		return models.Relation{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Println("GetRelation: API returned status", resp.StatusCode)
		return models.Relation{}, fmt.Errorf("relation API returned status %d", resp.StatusCode)
	}

	err = json.NewDecoder(resp.Body).Decode(&relation)
	if err != nil {
		log.Println("GetRelation: could not read JSON:", err)
		return models.Relation{}, err
	}

	// Save to the cache while holding the lock.
	relationMu.Lock()
	relationCache[id] = relation
	relationMu.Unlock()

	return relation, nil
}
