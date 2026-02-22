package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	handl "github.com/bereke1t2/addis-stream/internal/delivery/http"
	"github.com/bereke1t2/addis-stream/internal/infrastructure/persistence"
	"github.com/bereke1t2/addis-stream/internal/usecase"
	"github.com/prometheus/client_golang/prometheus/promhttp"

)


func main() {

	// Initialize database connection
	db, err := sql.Open("postgres", os.Getenv("DB_URL"))
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	repo := persistence.NewPostgresTaxiRepository(db)
    useCase := usecase.NewTaxiUseCase(repo) // useCase is a *TaxiUseCase

    // Pass the pointer directly
    handler := handl.NewTaxiHandler(useCase) 

	// Set up HTTP server
	http.HandleFunc("/ping", handler.PingHandler)
	http.Handle("/metrics", promhttp.Handler())
	log.Println("Server is running on port 9090...")
	if err := http.ListenAndServe(":9090", nil); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}