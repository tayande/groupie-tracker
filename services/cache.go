package services

import (
	"sync"

	"groupie-tracker/models"
)

var artistCache []models.Artist

var relationCache = map[int]models.Relation{}

// relationMu is a lock. Only one visitor at a time can read or
// write relationCache, which stops the "concurrent map writes" crash.
var relationMu sync.Mutex
