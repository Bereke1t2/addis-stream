package main

import (
	"log"
	"net/http"
	handl "github.com/bereke1t2/addis-stream/internal/delivery/http"
	"github.com/bereke1t2/addis-stream/internal/infrastructure/persistence"
	"github.com/bereke1t2/addis-stream/internal/usecase"
)


func main() {
	repo := persistence.NewConsoleTaxiRepository()
    useCase := usecase.NewTaxiUseCase(repo) // useCase is a *TaxiUseCase

    // Pass the pointer directly
    handler := handl.NewTaxiHandler(useCase) 

	// Set up HTTP server
	http.HandleFunc("/ping", handler.PingHandler)
	log.Println("Server is running on port 9090...")
	if err := http.ListenAndServe(":9090", nil); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}