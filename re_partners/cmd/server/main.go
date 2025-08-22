package main

import (
	"log"
	"net/http"
	"pack-calculator/internal/calculator"
	httpHandler "pack-calculator/internal/handler/http"
	"pack-calculator/internal/store"
	"time"
)

func main() {
	initialPackSizes := []int{250, 500, 1000, 2000, 5000}
	dataStore := store.NewInMemoryStore(initialPackSizes)
	packCalculator := calculator.NewService()

	handler := httpHandler.NewPackHandler(dataStore, packCalculator)

	mux := http.NewServeMux()

	fileServer := http.FileServer(http.Dir("./static/"))
	mux.Handle("/", fileServer)
	mux.HandleFunc("GET /api/packs", handler.GetPackSizes)
	mux.HandleFunc("PUT /api/packs", handler.UpdatePackSizes)
	mux.HandleFunc("POST /api/calculate", handler.CalculatePacks)

	server := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	log.Println("Server starting on :8080")
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("Could not start server: %s\n", err)
	}
}
