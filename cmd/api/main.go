package main

import (
	"fmt"
	"log"
	"net/http"
)

// This will be implemented in Phase 2
func main() {
	log.Println("Go Reddit Scraper - API Service")
	log.Println("Phase 2: Decoupling & API Development")

	// TODO: Initialize database connection
	// TODO: Set up HTTP routes
	// TODO: Implement /api/ideas/today endpoint
	// TODO: Implement /api/ideas/archive endpoint

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Go Reddit Scraper API - Coming in Phase 2")
	})

	log.Println("API service placeholder - not yet implemented")
}
