package http

import (
	"encoding/json"
	"net/http"

	"github.com/bereke1t2/addis-stream/internal/domain"
	"github.com/bereke1t2/addis-stream/internal/usecase"
)

type TaxiHandler struct {
	useCase usecase.TaxiUseCase
}

func NewTaxiHandler(useCase *usecase.TaxiUseCase) *TaxiHandler {
	return &TaxiHandler{useCase: *useCase}
}

func (h *TaxiHandler) PingHandler(w http.ResponseWriter, r *http.Request) {
    // 1. Create a NEW pointer for every single request
    ping := new(domain.TaxiPing) 

    // 2. Decode directly into that new pointer
    if err := json.NewDecoder(r.Body).Decode(ping); err != nil {
        http.Error(w, "Invalid request payload", http.StatusBadRequest)
        return
    }
    defer r.Body.Close()

    // 3. Pass the unique pointer to the UseCase
    if err := h.useCase.Ingest(r.Context(), ping); err != nil {
        http.Error(w, "Failed to ingest data", http.StatusInternalServerError)
        return
    }
    
    w.WriteHeader(http.StatusAccepted) // Google Standard: 202 Accepted for async work
    _, _ = w.Write([]byte("Data ingested successfully"))
}